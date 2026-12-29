package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"telemq/internal/httpapi"
	"telemq/internal/repo"
)

// ---------------------------------------------------------------------------
// 公共夹具：每台设备的读数取值在 repo.NewStore 里由下标确定，此处独立复算。
// ---------------------------------------------------------------------------

type env struct {
	st  *repo.Store
	lw  *httpapi.LogWriter
	svc *httpapi.Service
	h   http.Handler
}

func newEnv(n int) *env {
	st := repo.NewStore(n)
	lw := httpapi.NewLogWriter()
	svc := httpapi.NewService(st, lw)
	return &env{st: st, lw: lw, svc: svc, h: svc.Handler()}
}

func devID(i int) string {
	s := "0000" + itoa(i)
	return "DEV-" + s[len(s)-4:]
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [12]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// expect 复算第 i 台设备（i 从 1 起）的 total 与 max。
func expect(i int) (total, max int) {
	for k := 1; k <= repo.ReadingsPerDevice; k++ {
		v := 20*k + (i*3+k)%11
		total += v
		if v > max {
			max = v
		}
	}
	return
}

func (e *env) get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func (e *env) bodyMap(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("期望: 响应体是合法 JSON；实测解析失败 err=%v body=%q", err, rec.Body.String())
	}
	return m
}

// ---------------------------------------------------------------------------
// R 组：接口契约与回归（旧行为不能被改坏）
// ---------------------------------------------------------------------------

func TestR_Contract(t *testing.T) {
	t.Run("200_fields", func(t *testing.T) {
		e := newEnv(40)
		rec := e.get(t, "/devices/DEV-0005/latest")
		if rec.Code != 200 {
			t.Fatalf("期望: 200；实测: %d", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("期望: Content-Type 含 application/json；实测: %q", ct)
		}
		var got repo.Snapshot
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("期望: 200 响应可解码为 Snapshot；实测: %v", err)
		}
		total, max := expect(5)
		if got.DeviceID != "DEV-0005" || got.Site != "站 5" {
			t.Fatalf("期望: device=DEV-0005 site=站 5；实测: %q %q", got.DeviceID, got.Site)
		}
		if got.Count != 4 || len(got.Readings) != 4 {
			t.Fatalf("期望: count=4 且 readings 长度 4；实测: count=%d len=%d", got.Count, len(got.Readings))
		}
		if got.Total != total || got.Max != max {
			t.Fatalf("期望: total=%d max=%d；实测: total=%d max=%d", total, max, got.Total, got.Max)
		}
		if got.Readings[2].Metric != "bat" || got.Readings[2].Seq != 3 || got.Readings[2].Value != 20*3+(5*3+3)%11 {
			t.Fatalf("期望: readings[2]=bat/seq3/value%d；实测: %+v", 20*3+(5*3+3)%11, got.Readings[2])
		}
	})

	t.Run("not_found", func(t *testing.T) {
		e := newEnv(40)
		rec := e.get(t, "/devices/DEV-9999/latest")
		if rec.Code != 404 {
			t.Fatalf("期望: 404；实测: %d", rec.Code)
		}
		m := e.bodyMap(t, rec)
		if m["code"] != "NOT_FOUND" {
			t.Fatalf("期望: code=NOT_FOUND；实测: %v", m["code"])
		}
	})

	t.Run("bad_id", func(t *testing.T) {
		e := newEnv(40)
		for _, p := range []string{"/devices", "/devices/", "/devices/DEV-0005", "/devices/DEV-0005/other"} {
			rec := e.get(t, p)
			if rec.Code != 400 {
				t.Fatalf("期望: %s 回 400；实测: %d", p, rec.Code)
			}
			if m := e.bodyMap(t, rec); m["code"] != "BAD_ID" {
				t.Fatalf("期望: %s 的 code=BAD_ID；实测: %v", p, m["code"])
			}
		}
	})

	t.Run("method", func(t *testing.T) {
		e := newEnv(40)
		rec := httptest.NewRecorder()
		e.h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/devices/DEV-0005/latest", nil))
		if rec.Code != 405 {
			t.Fatalf("期望: 405；实测: %d", rec.Code)
		}
		if m := e.bodyMap(t, rec); m["code"] != "METHOD_NOT_ALLOWED" {
			t.Fatalf("期望: code=METHOD_NOT_ALLOWED；实测: %v", m["code"])
		}
	})

	t.Run("log_line", func(t *testing.T) {
		e := newEnv(40)
		_ = e.get(t, "/devices/DEV-0005/latest")
		lines := e.lw.Lines()
		if len(lines) != 1 {
			t.Fatalf("期望: 一条访问日志；实测: %d 条", len(lines))
		}
		if !strings.HasPrefix(lines[0], "req id=DEV-0005 status=200 ms=") {
			t.Fatalf("期望: 日志形如 req id=DEV-0005 status=200 ms=<n>；实测: %q", lines[0])
		}
	})

	t.Run("summary_fields", func(t *testing.T) {
		e := newEnv(40)
		rec := e.get(t, "/devices/DEV-0024/latest")
		if rec.Code != 200 {
			t.Fatalf("期望: 200；实测: %d", rec.Code)
		}
		m := e.bodyMap(t, rec)
		for _, k := range []string{"device", "site", "count", "total", "max", "readings"} {
			if _, ok := m[k]; !ok {
				t.Fatalf("期望: 响应含字段 %s；实测: 缺失", k)
			}
		}
		total, max := expect(24)
		if int(m["total"].(float64)) != total || int(m["max"].(float64)) != max {
			t.Fatalf("期望: total=%d max=%d；实测: %v %v", total, max, m["total"], m["max"])
		}
	})
}

// ---------------------------------------------------------------------------
// N 组：后端调用放大
// ---------------------------------------------------------------------------

func TestN1_SingleRequestBackendCalls(t *testing.T) {
	e := newEnv(40)
	rec := e.get(t, "/devices/DEV-0007/latest")
	if rec.Code != 200 {
		t.Fatalf("期望: 200；实测: %d", rec.Code)
	}
	if d, r := e.st.DeviceCalls(), e.st.ReadCalls(); d != 1 || r != 1 {
		t.Fatalf("期望: 单请求 deviceCalls=1 readCalls=1；实测: deviceCalls=%d readCalls=%d", d, r)
	}
	if got := e.svc.BackendCalls(); got != 2 {
		t.Fatalf("期望: 探针 BackendCalls=2；实测: %d", got)
	}
	// 同一设备再请求一次：后端必须再被调用一遍（不得用进程内缓存冒充优化）
	if rec := e.get(t, "/devices/DEV-0007/latest"); rec.Code != 200 {
		t.Fatalf("期望: 第二次请求 200；实测: %d", rec.Code)
	}
	if d, r := e.st.DeviceCalls(), e.st.ReadCalls(); d != 2 || r != 2 {
		t.Fatalf("期望: 两次请求 deviceCalls=2 readCalls=2；实测: deviceCalls=%d readCalls=%d", d, r)
	}
}

func TestN2_NotFoundNoFanout(t *testing.T) {
	e := newEnv(40)
	rec := e.get(t, "/devices/DEV-9999/latest")
	if rec.Code != 404 {
		t.Fatalf("期望: 404；实测: %d", rec.Code)
	}
	if d := e.st.DeviceCalls(); d != 1 {
		t.Fatalf("期望: 未知设备 deviceCalls=1；实测: %d", d)
	}
	if r := e.st.ReadCalls(); r > 1 {
		t.Fatalf("期望: 未知设备 readCalls ≤ 1；实测: %d", r)
	}
}

func TestN3_ConcurrentNoCrossTalk(t *testing.T) {
	const n = 24
	e := newEnv(40)
	var wg sync.WaitGroup
	bad := make([]string, n)
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rec := httptest.NewRecorder()
			e.h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/devices/"+devID(i)+"/latest", nil))
			if rec.Code != 200 {
				bad[i-1] = "status=" + itoa(rec.Code)
				return
			}
			var got repo.Snapshot
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				bad[i-1] = "decode:" + err.Error()
				return
			}
			total, max := expect(i)
			if got.DeviceID != devID(i) || got.Total != total || got.Max != max || len(got.Readings) != 4 {
				bad[i-1] = "body mismatch device=" + got.DeviceID
			}
		}(i)
	}
	wg.Wait()
	for i, b := range bad {
		if b != "" {
			t.Fatalf("期望: 第 %d 个并发请求回自己那台设备的快照；实测: %s", i+1, b)
		}
	}
	if d, r := e.st.DeviceCalls(), e.st.ReadCalls(); d != n || r != n {
		t.Fatalf("期望: 24 并发 deviceCalls=24 readCalls=24；实测: deviceCalls=%d readCalls=%d", d, r)
	}
}

// ---------------------------------------------------------------------------
// P 组：并行与不泄漏
// ---------------------------------------------------------------------------

// pollUntil 是本题唯一允许的等待手段：以 50ms 间隔轮询 cond，最多等 5s。
// 它只用来等状态收敛（goroutine 收尾），判定看 cond 的真值，不比墙钟阈值。
func pollUntil(cond func() bool, max time.Duration) bool {
	limit := time.Now().Add(max)
	for {
		if cond() {
			return true
		}
		if time.Now().After(limit) {
			return false
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestP1_ParallelDeviceAndReadings(t *testing.T) {
	// 注入延迟只负责撑出并发窗口，本身不参与判定；
	// 红绿看 fake backend 自己记的「最大同时在飞请求数」。
	e := newEnv(40)
	e.st.SetDelay(140 * time.Millisecond)
	rec := e.get(t, "/devices/DEV-0003/latest")
	if rec.Code != 200 {
		t.Fatalf("期望: 200；实测: %d", rec.Code)
	}
	if p := e.st.PeakInFlight(); p < 2 {
		t.Fatalf("期望: Device 与 ReadingsOf 同时在飞（fake backend 观测到的最大并发 ≥2）；实测: %d", p)
	}
	if d, r := e.st.DeviceCalls(), e.st.ReadCalls(); d != 1 || r != 1 {
		t.Fatalf("期望: 并发不放大调用 deviceCalls=1 readCalls=1；实测: %d %d", d, r)
	}
}

func TestP2_NoGoroutineLeak(t *testing.T) {
	e := newEnv(40)
	// 基线：轮询等 goroutine 数稳定（连续 3 次 50ms 读数相同，最多等 5s）
	before := runtime.NumGoroutine()
	stable := 0
	pollUntil(func() bool {
		cur := runtime.NumGoroutine()
		if cur == before {
			stable++
		} else {
			before, stable = cur, 1
		}
		return stable >= 3
	}, 5*time.Second)
	for i := 0; i < 10; i++ {
		_ = e.get(t, "/devices/"+devID(i+1)+"/latest")
	}
	// 收尾是异步的：轮询等它回落到基线内（最长 5s、间隔 50ms），等不到即判泄漏
	ok := pollUntil(func() bool { return runtime.NumGoroutine() <= before+2 }, 5*time.Second)
	if after := runtime.NumGoroutine(); !ok || after > before+2 {
		t.Fatalf("期望: 10 次请求后 goroutine 5s 内回落到 ≤%d（基线 %d+2）；实测: %d", before+2, before, after)
	}
}

// ---------------------------------------------------------------------------
// B 组：链路预算与取消传播
// ---------------------------------------------------------------------------

func TestB1_Deadline504WithinBudget(t *testing.T) {
	// 下游延迟 800ms 远大于 250ms 预算：预算必先到，出口唯一，不掺墙钟判定。
	e := newEnv(40)
	e.st.SetDelay(800 * time.Millisecond)
	rec := e.get(t, "/devices/DEV-0004/latest")
	if rec.Code != 504 {
		t.Fatalf("期望: 504；实测: %d", rec.Code)
	}
	seen, rem := e.st.DeadlineSeen()
	if seen < 1 {
		t.Fatalf("期望: 下游 ctx 带 deadline（250ms 预算接到后端调用）；实测: 未观察到 deadline")
	}
	if rem > 250*time.Millisecond || rem < 100*time.Millisecond {
		t.Fatalf("期望: 下游 deadline 剩余 ≤250ms 预算且 >100ms（未提前耗尽）；实测: %v", rem)
	}
	if m := e.bodyMap(t, rec); m["code"] != "DEADLINE_EXCEEDED" {
		t.Fatalf("期望: code=DEADLINE_EXCEEDED；实测: %v", m["code"])
	}
	if got := e.svc.BudgetHits(); got != 1 {
		t.Fatalf("期望: BudgetHits=1；实测: %d", got)
	}
}

func TestB2_NoRetryAmplification(t *testing.T) {
	e := newEnv(40)
	e.st.SetDelay(800 * time.Millisecond)
	rec := e.get(t, "/devices/DEV-0006/latest")
	if rec.Code != 504 {
		t.Fatalf("期望: 504；实测: %d", rec.Code)
	}
	if d, r := e.st.DeviceCalls(), e.st.ReadCalls(); d > 1 || r > 1 {
		t.Fatalf("期望: 超时路径不重试（deviceCalls≤1 readCalls≤1）；实测: %d %d", d, r)
	}
}

func TestB3_ClientCancelPropagates(t *testing.T) {
	e := newEnv(40)
	e.st.SetDelay(600 * time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// 取消时刻不用定时器猜：轮询等到后端确实在飞了再取消
	go func() {
		pollUntil(func() bool { return e.st.InFlight() >= 1 }, 5*time.Second)
		cancel()
	}()
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/devices/DEV-0008/latest", nil).WithContext(ctx))
	if got := e.st.CancelSeen(); got < 1 {
		t.Fatalf("期望: fake backend 观察到 ctx.Err()==context.Canceled（次数 ≥1）；实测: %d", got)
	}
	if got := e.st.Cancels(); got < 1 {
		t.Fatalf("期望: 后端调用被取消（cancels≥1）；实测: %d", got)
	}
	if rec.Code == 200 {
		t.Fatalf("期望: 取消后不回 200；实测: %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// E 组：编码契约 / 分配预算 / 故障脱敏 / 日志格式
// ---------------------------------------------------------------------------

func sampleSnap() repo.Snapshot {
	return repo.Snapshot{
		DeviceID: "DEV-0005", Site: "站 5", Count: 4, Total: 226, Max: 88,
		Readings: []repo.Reading{
			{Metric: "temp", Value: 25, Seq: 1},
			{Metric: "hum", Value: 46, Seq: 2},
			{Metric: "bat", Value: 67, Seq: 3},
			{Metric: "sig", Value: 88, Seq: 4},
		},
	}
}

func TestE1_EncodeLatestAppendsToDst(t *testing.T) {
	snap := sampleSnap()
	const prefix = "PREFIX:"
	out, err := httpapi.EncodeLatest([]byte(prefix), snap)
	if err != nil {
		t.Fatalf("期望: 正常快照无错；实测: %v", err)
	}
	if !strings.HasPrefix(string(out), prefix) {
		t.Fatalf("期望: 追加到 dst 尾部（保留前缀）；实测: %q", string(out[:min(len(out), 24)]))
	}
	var got repo.Snapshot
	if err := json.Unmarshal(out[len(prefix):], &got); err != nil {
		t.Fatalf("期望: 前缀之后是合法 JSON；实测: %v body=%q", err, string(out))
	}
	if got.DeviceID != snap.DeviceID || got.Total != 226 || got.Max != 88 || len(got.Readings) != 4 {
		t.Fatalf("期望: 字段往返一致；实测: %+v", got)
	}
	if _, err := httpapi.EncodeLatest(nil, repo.Snapshot{}); err == nil {
		t.Fatalf("期望: 空 device 快照回 error；实测: nil")
	}
}

func TestE2_EncodeAllocsBudget(t *testing.T) {
	snap := sampleSnap()
	buf := make([]byte, 0, 1024)
	var out []byte
	var err error
	allocs := testing.AllocsPerRun(200, func() {
		out, err = httpapi.EncodeLatest(buf[:0], snap)
	})
	if err != nil {
		t.Fatalf("期望: 无错；实测: %v", err)
	}
	if len(out) == 0 {
		t.Fatalf("期望: 产出非空；实测: 空")
	}
	if allocs > 0.5 {
		t.Fatalf("期望: 每次编码分配 ≤0.5 次；实测: %.2f", allocs)
	}
}

func TestE3_UpstreamFaultSanitized(t *testing.T) {
	e := newEnv(40)
	e.st.SetFault("DEV-0007")
	rec := e.get(t, "/devices/DEV-0007/latest")
	if rec.Code != 502 {
		t.Fatalf("期望: 502；实测: %d", rec.Code)
	}
	m := e.bodyMap(t, rec)
	if m["code"] != "UPSTREAM_FAILED" {
		t.Fatalf("期望: code=UPSTREAM_FAILED；实测: %v", m["code"])
	}
	body := rec.Body.String()
	for _, leak := range []string{"tsdb", "shard", "10.0.0.9", "refused"} {
		if strings.Contains(body, leak) {
			t.Fatalf("期望: 响应体不泄露后端细节（含 %q）；实测: %q", leak, body)
		}
	}
	if e.st.ReadCalls() != 1 {
		t.Fatalf("期望: 故障路径不重试 readCalls=1；实测: %d", e.st.ReadCalls())
	}
}

func TestE4_LogLineAllocs(t *testing.T) {
	buf := make([]byte, 0, 128)
	var out []byte
	allocs := testing.AllocsPerRun(200, func() {
		out = httpapi.AppendLog(buf[:0], "DEV-0007", 200, 7)
	})
	if string(out) != "req id=DEV-0007 status=200 ms=7\n" {
		t.Fatalf("期望: 日志行格式固定；实测: %q", string(out))
	}
	if allocs > 0.5 {
		t.Fatalf("期望: 拼日志每次分配 ≤0.5 次；实测: %.2f", allocs)
	}
}

// ---------------------------------------------------------------------------
// Q 组：探针真实性
// ---------------------------------------------------------------------------

func TestQ1_BackendCallsProbe(t *testing.T) {
	e := newEnv(40)
	_ = e.get(t, "/devices/DEV-0002/latest")
	if got := e.svc.BackendCalls(); got != 2 {
		t.Fatalf("期望: 一次成功请求后 BackendCalls=2；实测: %d", got)
	}
	_ = e.get(t, "/devices/DEV-9999/latest")
	if got, want := e.svc.BackendCalls(), e.st.DeviceCalls()+e.st.ReadCalls(); got != want {
		t.Fatalf("期望: BackendCalls 与后端真实调用数一致（%d）；实测: %d", want, got)
	}
}

func TestQ2_BudgetHitsProbe(t *testing.T) {
	e := newEnv(40)
	e.st.SetDelay(400 * time.Millisecond)
	_ = e.get(t, "/devices/DEV-0009/latest")
	_ = e.get(t, "/devices/DEV-0010/latest")
	if got := e.svc.BudgetHits(); got != 2 {
		t.Fatalf("期望: 两次 504 后 BudgetHits=2；实测: %d", got)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
