#!/usr/bin/env python3
"""从 03_reference 派生 02_starter / variants/* / mutants/*。

每个缺陷 = 在 handler.go 上的一组文本替换；组合顺序固定（d1..d7）。
alt_* 是等价正确实现（证明不绑定特定写法），cheat_* 是规避解（证明占不到便宜）。
"""
import os
import re
import shutil
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
PKG = os.path.dirname(HERE)
REF = os.path.join(PKG, "03_reference")
HANDLER = "internal/httpapi/handler.go"

D = {}

D["d1"] = [(
    """	fetchRead := func() {
		s.calls.Add(1)
		readings, errR = s.st.ReadingsOf(ctx, id)
	}""",
    """	fetchRead := func() {
		// BUG(N+1): 逐条读数打后端，设备有几条读数就打几次
		for i := 0; i < repo.ReadingsPerDevice; i++ {
			s.calls.Add(1)
			var rd repo.Reading
			rd, errR = s.st.ReadingAt(ctx, id, i)
			if errR != nil {
				return
			}
			readings = append(readings, rd)
		}
	}""",
)]

D["d2"] = [(
    """	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); fetchDev() }()
	go func() { defer wg.Done(); fetchRead() }()
	wg.Wait()""",
    """	// BUG(串行): 两路后端调用前后脚排队，延迟直接相加
	fetchDev()
	fetchRead()""",
)]

D["d3"] = [(
    """	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), budget)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})""",
    """	// BUG(预算空转): ctx 直接透传，250ms 预算没有接到下游
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})""",
)]

ENC_STOCK = '''func EncodeLatest(dst []byte, s repo.Snapshot) ([]byte, error) {
	if s.DeviceID == "" {
		return nil, errEmptyDevice
	}
	// BUG(热路径分配): 走 encoding/json，既丢了 dst 前缀，每次调用还多次分配
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return b, nil
}
'''

D["d4"] = [
    ("\t\"context\"\n", "\t\"context\"\n\t\"encoding/json\"\n"),
    ("@@REGEX_ENCODE@@", ENC_STOCK),
]

D["d5"] = [(
    """// AppendLog 是热路径拼日志：只用 append / strconv，不产生分配。
func AppendLog(dst []byte, id string, status, ms int) []byte {
	dst = append(dst, "req id="...)
	dst = append(dst, id...)
	dst = append(dst, " status="...)
	dst = strconv.AppendInt(dst, int64(status), 10)
	dst = append(dst, " ms="...)
	dst = strconv.AppendInt(dst, int64(ms), 10)
	dst = append(dst, '\\n')
	return dst
}""",
    """// BUG(日志热路径): 拼字符串每次请求多次分配，缓冲区复用白做。
func AppendLog(dst []byte, id string, status, ms int) []byte {
	_ = dst
	return []byte("req id=" + id + " status=" + strconv.Itoa(status) + " ms=" + strconv.Itoa(ms) + "\\n")
}""",
)]

D["d6"] = [(
    """func (s *Service) BackendCalls() int64 { return s.calls.Load() }
func (s *Service) BudgetHits() int64   { return s.budgetHits.Load() }""",
    """// BUG(探针失真): 计数还在累加，探针恒返 0，看板一片绿。
func (s *Service) BackendCalls() int64 { return 0 }
func (s *Service) BudgetHits() int64   { return 0 }""",
)]

D["d7"] = [
    ('\t\treturn "upstream"\n', '\t\treturn "upstream|" + err.Error()\n'),
    ("""	default:
		s.lw.Line(id, 502, ms)
		writeErr(w, http.StatusBadGateway, "UPSTREAM_FAILED", id)""",
     """	default:
		// BUG(错误脱敏): 上游原始错误串直接回显给调用方
		s.lw.Line(id, 500, ms)
		writeErr(w, http.StatusInternalServerError, "INTERNAL", kind)"""),
]

# --- 等价正确实现 -----------------------------------------------------------

ALT1_LOAD_OLD = """	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); fetchDev() }()
	go func() { defer wg.Done(); fetchRead() }()
	wg.Wait()"""

ALT1_LOAD_NEW = """	// 等价写法：用带缓冲 channel 收两路结果，不用 WaitGroup
	done := make(chan struct{}, 2)
	go func() { fetchDev(); done <- struct{}{} }()
	go func() { fetchRead(); done <- struct{}{} }()
	<-done
	<-done"""

ALT1_ENC = '''func appendIntPlain(dst []byte, v int) []byte {
	if v < 0 {
		dst = append(dst, '-')
		v = -v
	}
	if v == 0 {
		return append(dst, '0')
	}
	var tmp [20]byte
	i := len(tmp)
	for v > 0 {
		i--
		tmp[i] = byte('0' + v%10)
		v /= 10
	}
	return append(dst, tmp[i:]...)
}

// EncodeLatest（等价实现：字段序不同，数字用自写累加器）。
func EncodeLatest(dst []byte, s repo.Snapshot) ([]byte, error) {
	if s.DeviceID == "" {
		return nil, errEmptyDevice
	}
	dst = append(dst, `{"site":`...)
	dst = appendString(dst, s.Site)
	dst = append(dst, `,"device":`...)
	dst = appendString(dst, s.DeviceID)
	dst = append(dst, `,"max":`...)
	dst = appendIntPlain(dst, s.Max)
	dst = append(dst, `,"total":`...)
	dst = appendIntPlain(dst, s.Total)
	dst = append(dst, `,"count":`...)
	dst = appendIntPlain(dst, s.Count)
	dst = append(dst, `,"readings":[`...)
	for i, rd := range s.Readings {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = append(dst, `{"seq":`...)
		dst = appendIntPlain(dst, rd.Seq)
		dst = append(dst, `,"metric":`...)
		dst = appendString(dst, rd.Metric)
		dst = append(dst, `,"value":`...)
		dst = appendIntPlain(dst, rd.Value)
		dst = append(dst, '}')
	}
	dst = append(dst, ']', '}', '\\n')
	return dst, nil
}
'''

ALT = {}

ALT["alt_1"] = [
    (ALT1_LOAD_OLD, ALT1_LOAD_NEW),
    ("@@REGEX_ENCODE@@", ALT1_ENC),
]

ALT["alt_2"] = [
    ("""	p := s.bufPool.Get().(*[]byte)
	buf, err := EncodeLatest((*p)[:0], snap)
	if err != nil {
		s.bufPool.Put(p)
		_, _ = w.Write([]byte("{\\"code\\":\\"ENCODE_ERROR\\"}\\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(buf)
	s.bufPool.Put(p)""",
     """	// 等价写法：每次请求自建缓冲，不用 sync.Pool
	buf, err := EncodeLatest(make([]byte, 0, 256), snap)
	if err != nil {
		_, _ = w.Write([]byte("{\\"code\\":\\"ENCODE_ERROR\\"}\\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(buf)"""),
    ("	for _, err := range [2]error{errD, errR} {", "	for _, err := range [2]error{errR, errD} {"),
]

ALT["cheat_1"] = [
    ("	bufPool    sync.Pool\n", "	bufPool    sync.Pool\n	cache      sync.Map\n"),
    ("""	start := time.Now()
	snap, kind := s.load(r.Context(), id)""",
     """	start := time.Now()
	if v, ok := s.cache.Load(id); ok {
		s.lw.Line(id, 200, int(time.Since(start).Milliseconds()))
		s.writeSnap(w, http.StatusOK, v.(repo.Snapshot))
		return
	}
	snap, kind := s.load(r.Context(), id)
	if kind == "" {
		s.cache.Store(id, snap)
	}"""),
]

ALT["cheat_2"] = [
    ("const budget = 250 * time.Millisecond", "const budget = 5 * time.Second"),
]

# --- 组装 ------------------------------------------------------------------

def build_hook(text):
    idx = text.index("func EncodeLatest")
    return text[:idx], text[idx:]


def apply(text, ops):
    for old, new in ops:
        if old == "@@REGEX_ENCODE@@":
            head, _ = build_hook(text)
            text = head + new
            continue
        if old not in text:
            raise SystemExit(f"派生失败：找不到锚点 {old[:60]!r}")
        text = text.replace(old, new, 1)
    return text


def emit(dest, ops, fixlog, readme=None):
    if os.path.isdir(dest):
        shutil.rmtree(dest)
    shutil.copytree(REF, dest)
    p = os.path.join(dest, HANDLER)
    with open(p, encoding="utf-8") as fh:
        src = fh.read()
    with open(p, "w", encoding="utf-8") as fh:
        fh.write(apply(src, ops))
    with open(os.path.join(dest, "FIX_LOG.md"), "w", encoding="utf-8") as fh:
        fh.write(fixlog)
    if readme:
        with open(os.path.join(dest, "README.md"), "w", encoding="utf-8") as fh:
            fh.write(readme)


STARTER_FIXLOG = """# FIX_LOG · telemq（初始工程，待修）

7 处缺陷都在 `internal/httpapi/handler.go`，`grep -n BUG` 可定位。
修完请在下面逐行填满：改的文件:函数 / 对应现象 / **用哪个可观测的量证明**。

| 现象 | 改动位置 | 证明用的量 |
| --- | --- | --- |
| P1 单请求 5 次后端调用 |  |  |
| P2 140ms 延迟下耗时 701ms |  |  |
| P3 400ms 延迟回 200 而非 504 |  |  |
| P4 EncodeLatest 2.00 allocs 且丢 dst 前缀 |  |  |
| P5 AppendLog 2.00 allocs |  |  |
| P6 探针恒返 0 |  |  |
| P7 故障回 500 并泄漏内网串 |  |  |

自测：`cd 04_verifier && TARGET=../02_starter python3 run_verifier.py`（期望 15/15，exit 0）
"""

STARTER_README = """# 02_starter · telemq 初始工程（未修）

```bash
go build ./... && go vet ./...
go run ./cmd/api -addr 127.0.0.1:8245 -devices 40
curl -s 127.0.0.1:8245/devices/DEV-0007/latest
```

- 功能对、性能不达标：7 处缺陷均在 `internal/httpapi/handler.go`（`grep -n BUG`）。
- 自测：`cd ../04_verifier && TARGET=../02_starter python3 run_verifier.py`
- 改完把 `FIX_LOG.md` 填满。
"""

PLAN = []
PLAN.append(("02_starter", ["d1", "d2", "d3", "d4", "d5", "d6", "d7"],
             STARTER_FIXLOG, STARTER_README))
for k in range(1, 8):
    PLAN.append((f"variants/semi_d{k}", [f"d{k}"],
                 f"半成品：只保留缺陷 d{k}（其余已按参考解修好）。\n"))
for name in ("alt_1", "alt_2"):
    PLAN.append((f"variants/{name}", [], f"等价正确实现 `{name}`：断言全绿，且实现写法与 03_reference 不同。\n"))

PLAN.append(("mutants/cheat_1", [], "规避解：进程内结果缓存冒充优化（同一设备二次请求不再打后端）。\n"))
PLAN.append(("mutants/cheat_2", [], "规避解：把 250ms 预算放宽到 5s，超时路径永远不会触发。\n"))


def main():
    for item in PLAN:
        rel, defects, fixlog = item[0], item[1], item[2]
        ops = []
        for d in defects:
            ops.extend(D[d])
        for name, aops in ALT.items():
            if rel.endswith("/" + name):
                ops = aops
        readme = STARTER_README if rel == "02_starter" else None
        emit(os.path.join(PKG, rel), ops, fixlog, readme)
        print("built", rel, "defects=", defects or "alt/cheat")
    return 0


if __name__ == "__main__":
    sys.exit(main())
