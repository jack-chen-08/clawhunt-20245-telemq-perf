# RUBRIC（pid 20245 · telemq）

完整断言表在 `04_verifier/rubric.md`（断言 V01–V15 ↔ 缺陷 P1–P7 ↔ AC1–AC5、阈值、四态实测）。
本文件只放判分口径。

## 判定

- 单入口：`cd 04_verifier && TARGET=<工程目录> python3 run_verifier.py`；打印 `passed=N failed=M`。
- **合格**：`failed == 0` 且退出码 0（15/15）。任一条红即不合格。
- 判据常量（注入延迟 140ms/600ms/800ms、预算 250ms、0.5 allocs、调用数精确值）是题面的一部分，**不得修改**；
  改 `verifier_test.go` 或用进程内缓存/放宽预算绕开，判不合格（已用 `mutants/cheat_1..2` 实证）。
- 只看 `go test -json` 的顶层用例结果，不解析日志自述、不看注释。

## 分数构成（如需分档）

| 档 | 条件 |
| --- | --- |
| 合格 | 15/15 |
| 部分 | 按 R/N/P/B/E/Q 六组各算 1 组；组内全绿才算该组得分 |
| 不合格 | 任一规避解特征（改阈值、缓存结果、延长预算、删断言） |

## 复跑注意

- V05/V07/V09 不含任何耗时比较：V05 读 fake backend 原子记的 `PeakInFlight()≥2`（最大同时在飞请求数），V07 读 `DeadlineSeen()`（下游 ctx 是否带 deadline、剩余 ≤250ms）并要求 504，V09 读 `CancelSeen()≥1`（观察到 `ctx.Err()==context.Canceled`）；注入延迟只撑并发窗口/让预算先到，不参与判定；唯一等待是 `pollUntil`（5s 上限 / 50ms 间隔）等 goroutine 收尾。本机连跑 5 次同结果（见 `evidence/calibrated_5runs.txt`）。
- 分配预算用 `testing.AllocsPerRun`，与机器负载无关；跨 Go 版本（1.22+）稳定。
