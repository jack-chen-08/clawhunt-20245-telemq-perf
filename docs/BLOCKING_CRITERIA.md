# BLOCKING_CRITERIA（pid 20245 · 一票否决）

满足任一即判不合格，不看其它得分项：

1. `run_verifier.py` 打印 `failed > 0` 或退出码非 0（含编译不过）。
2. 改了 `04_verifier/verifier_test.go` 或 `run_verifier.py` 里的判据/断言（注入延迟 140ms/600ms/800ms、预算常量 250ms、`PeakInFlight`/`DeadlineSeen`/`CancelSeen` 观测口径、0.5 allocs、调用数精确值）。
3. 改 `internal/repo`（模拟后端）来让计数变小：设备/读数数据、`delay` 默认值、`Fault` 行为、计数器语义都不是可改项。
4. 用进程内缓存/预置结果冒充优化：同一设备连续两次请求必须各打一遍后端（V02 直接查 `deviceCalls/readCalls` 翻倍）。
5. 放宽或删掉 250ms 预算、把 504 改成 200，或用重试补调用（V07/V08/V15 交叉打）。
6. 响应体泄漏后端原始错误串（`tsdb` / `shard` / `10.0.0.9` / `refused`）或把 502 改成 500（V12）。
7. 把 `EncodeLatest` / `AppendLog` 的零分配做成「返回共享静态切片」这类跨请求共享（并发下会被 V04 打穿）。
8. 交付物缺件：`01_requirement`/`02_starter`/`03_reference`/`04_verifier`/`05_license` 任一目录缺失或 README 与实跑不符。

## 不构成否决（允许）

- 写法自由：字段序、手写整数写入 vs `strconv.AppendInt`、`chan` 同步 vs `sync.WaitGroup`、`sync.Pool` vs 每请求 `make`——
  只要 15 条断言全绿即可（`variants/alt_1`、`variants/alt_2` 两种写法实测 15/15）。
- 新增辅助文件、新增内部函数、给 `Service` 加字段。
