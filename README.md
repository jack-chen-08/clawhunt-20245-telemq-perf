# 20245 · 设备遥测最新快照服务 telemq（B5 性能优化 · Go 1.22 标准库）

一句话：`telemq` 设备最新快照接口的 7 处热路径缺陷（逐条后端调用 / 两路串行 / 预算空转 / 编码分配与丢前缀 / 日志拼接分配 / 探针恒 0 / 上游错误未脱敏），配一套 15 条断言、可复跑的验收器。

## Layout

```
20245/pkg/
├── 01_requirement/需求说明.md     # 题面（背景、接口契约、7 处缺陷、验收口径）＋ AC.md / REQ.md（对照与原文摘录）
├── 02_starter/                    # 初始工程（带全部 7 处缺陷，原样交付；go build / go vet 干净）
├── 03_reference/                  # 参考解（参考解修好，含 starter_to_reference.diff）
├── 04_verifier/                   # 验收器（15 条断言，rubric.md / REVIEW.md / run_verifier.py）
├── 05_license/                    # LICENSE（MIT）+ 来源说明.md
├── docs/                          # BLOCKING_CRITERIA.md / MODEL_TRIAL.md / RUBRIC.md
├── variants/alt_1, alt_2          # 等价实现（不同写法，须同样 15/15）
├── variants/semi_d1 .. semi_d7    # 半成品（各咬住对应断言）
├── mutants/cheat_1, cheat_2       # 规避解（不得通过）
├── evidence/                      # 四态实跑原文 + 逐条证据 + manifest.json + SHA256SUMS.txt
├── tools/                         # collect_evidence.py / derive.py / matrix.py
├── scripts/gen_sha256sums.py      # 生成 evidence/SHA256SUMS.txt
├── README.md / RUN_LOG.md / PROVENANCE.md   # 本文件 / 实跑台账 / 逐文件来源
├── RIGHTS.md / SOURCES.md / Dockerfile / .dockerignore   # 包根四件（照 deliv4 模板填）
├── source-manifest.json / verify_sources.py # 源码逐字节清单与自检
└── matrix.json                    # 13 例四态矩阵的机器可读版
```

包根四件（RIGHTS.md / SOURCES.md / Dockerfile / .dockerignore）落在包根，编号目录 01–05 不动；两处位置对应同一件事，见 `RIGHTS.md` 与 `SOURCES.md`。

## 7 处缺陷（starter 原样交付，`grep -n BUG 02_starter/internal/httpapi/handler.go`）

1. **P1 单请求 5 次后端** — 每次 200 打 1 次 `Device` + 4 次 `ReadingAt`；期望 2 次（设备 1 + 整批读数 1）。
2. **P2 两路串行** — 设备信息与读数串行相加（140ms 注入下 701ms）；期望两路同时在飞：fake backend 观测到的最大并发 `PeakInFlight() ≥ 2`（串行实现恒 ≤1）。
3. **P3 预算空转** — 250ms 预算没有接到下游，400ms 注入下等 2.0s 回 200；期望把 250ms 预算接到下游 ctx（backend 观察到 deadline 且剩余 ≤250ms），到点回 `504 DEADLINE_EXCEEDED`。
4. **P4 编码分配 + 丢前缀** — `EncodeLatest` 走 `encoding/json`（2.00 allocs/次）且忽略传入 `dst`；期望 ≤ 0.5 allocs/次并保留前缀。
5. **P5 日志拼接分配** — `AppendLog` 用字符串拼接（2.00 allocs/次）；期望 ≤ 0.5 allocs/次零分配。
6. **P6 探针恒 0** — `BackendCalls()` / `BudgetHits()` 恒返 0；期望等于真实发生的调用数 / 超预算次数。
7. **P7 上游错误未脱敏** — 上游故障回 `500 INTERNAL` 并把内网地址吐给前端；期望 `502 UPSTREAM_FAILED` 不带内网地址。

## 复现（退出码已注在行尾）

```
cd 04_verifier && TARGET=../02_starter   python3 run_verifier.py   # exit 1（4 passed / 11 failed）
cd 04_verifier && TARGET=../03_reference python3 run_verifier.py   # exit 0（15 passed / 0 failed）
python3 tools/collect_evidence.py                                    # 全量证据重生成（约 90 s）
python3 verify_sources.py                                            # 源码清单逐字节核对
```

## 契约

- 退出码语义：验收器 `0` 全过；`1` 有断言失败（失败用例名单打印在末行）；`2` 输入/环境异常。
- 副作用：验收器把目标工程拷到临时目录再注入 `verifier_test.go`（不改交付包内任何文件）。
- 环境：WSL2 Linux，Go 1.26.8（`go.mod` 声明 `go 1.22`，仅标准库、无第三方模块、无网络），Python 3.13.18。
- **未在本机跑的项**：`docker run golang:1.22` 复跑（本机 docker 组权限不可用，`permission denied ... docker.sock`）；外部模型试跑（`docs/MODEL_TRIAL.md` 三档落点来自本机矩阵变体，不是第三方作答记录）。

## 实跑（四态矩阵，数字见 `evidence/04_matrix.txt` 与 `RUN_LOG.md`）

| Run | Target | 实测 |
|---|---|---|
| 01 | 02_starter | 4 passed / 11 failed，exit 1 |
| 02 | 03_reference | 15 passed / 0 failed，exit 0 |
| 03 | variants/alt_1 | 15 passed / 0 failed，exit 0 |
| 04 | variants/alt_2 | 15 passed / 0 failed，exit 0 |
| 05–11 | variants/semi_d1..d7 | 11/4、14/1、12/3、13/2、14/1、11/4、14/1 |
| 12–13 | mutants/cheat_1, cheat_2 | 14/1、12/3（均 exit 1） |

一句话口径：starter 4/15（11 红），reference 与两例等价实现 15/15（exit 0），7 例半成品与 2 例规避解各在自己对应断言上变红（exit 1）。

## v2 证据闸（定稿批次；不声明绝对日期）

| 项 | 实测 | 退出码 |
|---|---|---|
| `python3 <四态母版>/scripts/verify_manifest.py evidence/manifest.json --root .` | 8 条 criterion 全 PASS → `RESULT: READY_FOR_HUMAN_REVIEW` | 0 |
| `python3 <四态母版>/scripts/preflight.py .` | `hold=0 review=68` → `RESULT: REVIEW`（68 条全是 `.go` 不在 policy 扫描后缀表，`UNSCANNED_TYPE`；hold=0） | 0 |
| `python3 verify_sources.py` | 清单文件数 / 实测对齐（见 `evidence/07_sources.txt`） | 0 |
| `python3 scripts/gen_sha256sums.py . --check` | `SHA256SUMS OK` | 0 |
