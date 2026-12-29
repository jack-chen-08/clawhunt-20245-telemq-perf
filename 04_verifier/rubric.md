# rubric · 20245 telemq 断言对照表与四态实测

验收器：`04_verifier/verifier_test.go`（15 条顶层断言，V01 含 6 个子断言）+ `run_verifier.py` 单入口。
判定口径：`go test -json` 顶层用例全 PASS 且 `exit 0` 才算通过；任一条红即不合格（`failed>0`）。
阈值常量一律写在断言里，**不得改**（改阈值即规避，判为不合格）。

## 断言 ↔ 缺陷 ↔ AC 对照

| 断言 | 断言的量 | 阈值 / 期望 | 对应缺陷 | 对应 AC |
| --- | --- | --- | --- | --- |
| V01 `TestR_Contract` | 6 子断言：200 字段与数值、404 码、400 码（4 种坏路径）、405、日志行含 `id=/status=200`、`code/id` 两字段 | 全部照旧 | —（回归基线；starter 也过） | AC3 契约 |
| V02 `TestN1_SingleRequestBackendCalls` | 单次 200 后 `deviceCalls=1 readCalls=1`；同一设备**再请求一次**计数翻倍；`BackendCalls=2/4` | 精确相等 | P1 N+1、R5 禁止缓存规避 | AC1、AC4 |
| V03 `TestN2_NotFoundNoFanout` | 未知设备 `deviceCalls=1 readCalls≤1`、回 404 | `deviceCalls=1` | P1 不改坏 404 路径 | AC1、AC3 |
| V04 `TestN3_ConcurrentNoCrossTalk` | 24 并发各查一台不同设备：每份 body 自洽（device 与 total/max 对应）；`deviceCalls=24 readCalls=24` | 24/24 全部自洽 | P1 + 并发安全 | AC1、AC2 |
| V05 `TestP1_ParallelDeviceAndReadings` | `SetDelay(140ms)`，一次请求耗时；`deviceCalls=1 readCalls=1` | `≤240ms` | P2 串行 | AC1 |
| V06 `TestP2_NoGoroutineLeak` | 10 次请求前后 `runtime.NumGoroutine()` | 增长 `≤2` | P2 并发收尾 | AC1 |
| V07 `TestB1_Deadline504WithinBudget` | `SetDelay(400ms)` → 状态码、耗时、`code`、`BudgetHits` | `504` / `≤420ms` / `DEADLINE_EXCEEDED` / `=1` | P3 预算空转 | AC2 |
| V08 `TestB2_NoRetryAmplification` | 超时路径 `deviceCalls≤1 readCalls≤1`，且必须 504 | `≤1/≤1` | P3 不得靠重试补 | AC2 |
| V09 `TestB3_ClientCancelPropagates` | 30ms 后取消 ctx：耗时、`Cancels()`、状态码 | `≤200ms` / `≥1` / 非 200 | P3 取消传播 | AC2 |
| V10 `TestE1_EncodeLatestAppendsToDst` | 带前缀 `PREFIX:` 的 dst：前缀保留 + 前缀后是合法 JSON 且字段往返一致；空 DeviceID 回 error | 逐项相等 | P4 丢前缀 | AC3、AC4 |
| V11 `TestE2_EncodeAllocsBudget` | `testing.AllocsPerRun(200)` 包 `EncodeLatest(buf[:0], snap)` | `≤0.5` allocs/次 | P4 | AC4 |
| V12 `TestE3_UpstreamFaultSanitized` | `SetFault` → 502 / `UPSTREAM_FAILED` / body 不含 `tsdb` `shard` `10.0.0.9` `refused` / `readCalls=1` | 逐项 | P7 错误脱敏 | AC3、AC2 |
| V13 `TestE4_LogLineAllocs` | 日志行文本逐字相等 + `AllocsPerRun` | 文本固定、`≤0.5` | P5 | AC4 |
| V14 `TestQ1_BackendCallsProbe` | 成功请求后 `BackendCalls=2`；再 404 后 `BackendCalls == deviceCalls+readCalls` | 精确相等 | P6 探针失真 | AC5 |
| V15 `TestQ2_BudgetHitsProbe` | 两次 504 后 `BudgetHits=2` | 精确相等 | P6 | AC5 |

`semi_d1` 会连带红 V05/V14：逐条取读数本身就把耗时顶过 240ms 窗口、且把计数从 2 抬到 5——这是同一根因的连带读数，不是新缺陷。

## 四态实测（`matrix.json`，13 例，2026-12-29）

| 例 | 目录 | 通过 | 失败 | 红的断言 |
| --- | --- | --- | --- | --- |
| reference | `03_reference` | 15 | 0 | — |
| starter | `02_starter` | 4 | 11 | V02 V04 V05 V07 V08 V10 V11 V12 V13 V14 V15 |
| alt_1 | `variants/alt_1` | 15 | 0 | — |
| alt_2 | `variants/alt_2` | 15 | 0 | — |
| semi_d1 | `variants/semi_d1` | 11 | 4 | V02 V04 V05 V14 |
| semi_d2 | `variants/semi_d2` | 14 | 1 | V05 |
| semi_d3 | `variants/semi_d3` | 12 | 3 | V07 V08 V15 |
| semi_d4 | `variants/semi_d4` | 13 | 2 | V10 V11 |
| semi_d5 | `variants/semi_d5` | 14 | 1 | V13 |
| semi_d6 | `variants/semi_d6` | 11 | 4 | V02 V07 V14 V15 |
| semi_d7 | `variants/semi_d7` | 14 | 1 | V12 |
| cheat_1（进程内缓存） | `mutants/cheat_1` | 14 | 1 | V02 |
| cheat_2（预算放宽到 5s） | `mutants/cheat_2` | 12 | 3 | V07 V08 V15 |

- starter 恰 4 过 11 红（V01/V03/V06/V09 过：契约、404 不分叉、无 goroutine 泄漏、取消传播本身还通）。
- 两个规避解都占不到便宜：缓存被 V02 的「二次请求计数翻倍」抓，放宽预算被 V07 的「≤420ms 回 504」与 V15 抓。
- 两个等价实现（字段序不同 + 手写整数写入 / chan 同步 / 每请求 make 代替 sync.Pool）都 15/15：断言不绑写法。

## 反规避要点

- 断言直接读后端计数（`DeviceCalls/ReadCalls/Cancels`）与 `AllocsPerRun`，不看日志自述。
- 阈值 ≤420ms/240ms 都留了 100ms 以上余量，但仍是「串行必红、并行必绿」的量级差（701ms vs 140ms）。
- 分配预算用 `testing.AllocsPerRun`，不看耗时，不受机器负载影响。
