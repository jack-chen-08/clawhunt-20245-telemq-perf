# AC · 20245 验收标准逐条对照

原文（`REQ_FULL_20245.md` / 平台题面，逐字）与交付物、证据的对应：

| # | 验收标准（原文） | 本包由什么满足 | 可复现的证据 |
| --- | --- | --- | --- |
| AC1 | 一道完整的「Go 微服务·性能优化」题：任务说明、初始 workspace、参考解、verifier 齐全。 | 任务说明 `01_requirement/需求说明.md`；初始 workspace `02_starter/`（`go build`/`go vet` 干净，接口可用）；参考解 `03_reference/`；verifier `04_verifier/`；另附 2 例等价实现 `variants/alt_1..2`、7 例半成品 `variants/semi_d1..d7`、2 例规避解 `mutants/cheat_1..2` | `evidence/01_reference.txt`、`02_starter.txt`、`03_alt_and_semi.txt`、`04_matrix.txt` |
| AC2 | 环境能独立启动并稳定复现。 | 仅 Go 标准库、`go 1.22`、无网络无外部服务；`go run ./cmd/api -addr 127.0.0.1:8245 -devices 40` 即可起；同一命令连跑两次结果一致（fixture 由设备序号确定性推导） | `evidence/05_env.txt`（go 版本 / git 版本 / 启动 + 两次 curl 同一 body / verifier 连跑两次同结果） |
| AC3 | verifier 由工程师独立设计复核，覆盖功能与回归，含正确性检查，适用时含性能/交互。 | 15 条断言分 5 组：R 契约回归（V01，6 子项）、N 调用数（V02–V04）、P 并发与泄漏（V05–V06）、B 预算/取消（V07–V09）、E 编码与脱敏与日志分配（V10–V13）、Q 探针真实性（V14–V15）；性能用调用数/`AllocsPerRun`/在飞并发峰值/`ctx.Deadline` 剩余这类确定性观测量，不用墙钟单点 | `04_verifier/rubric.md`（断言↔缺陷↔AC 表）、`04_verifier/REVIEW.md`（复核记录）、`evidence/06_review.txt` |
| AC4 | 不完整实现与规避测试不通过；不同正确实现均通过。 | 四态矩阵 13 例：starter 4/15；7 例半成品各自咬住对应断言；2 例规避解被 V02/V07 打掉；2 例等价实现（不同字段序 + 手写整数写入 / chan 同步 / 每请求 make）均 15/15 | `evidence/04_matrix.txt`（=`matrix.json` 的人读版） |
| AC5 | 附来源与授权说明。 | `05_license/LICENSE`（MIT）、`05_license/来源说明.md`、`PROVENANCE.md`（逐文件来源）、`source-manifest.json` + `verify_sources.py`（sha256 可校验） | `evidence/07_sources.txt`（`python3 verify_sources.py` 自检输出） |

## 落地对照（题面 7 缺陷 → 断言）

| 缺陷 | 断言 | 实测读数（starter → reference） |
| --- | --- | --- |
| P1 单请求 5 次后端 | V02 V04 V14 | `readCalls 8→2`（两次请求）、`BackendCalls 0→2` |
| P2 串行 | V05 | `PeakInFlight() 1→2`（最大同时在飞请求数）且 `deviceCalls=1 readCalls=1` |
| P3 预算空转 | V07 V08 V15 | 下游 `ctx.Deadline` 被观察到且剩余 `≤250ms`、`504 DEADLINE_EXCEEDED`、`BudgetHits 0→1/2` |
| P4 编码分配 + 丢前缀 | V10 V11 | `2.00→0.00 allocs/次`，前缀保留 |
| P5 日志拼接 | V13 | `2.00→0.00 allocs/次` |
| P6 探针恒 0 | V14 V15 | `0→2`、`0→2` |
| P7 脱敏 | V12 | `500 INTERNAL（含 10.0.0.9）→502 UPSTREAM_FAILED` |

## 未做 / 边界（诚实说明）

- 未做外部模型试跑（`docs/MODEL_TRIAL.md` 的三档落点来自本机矩阵变体，不是第三方模型作答记录）。
- 判据全部确定性可观测：V05 读 fake backend 记录的 `PeakInFlight()≥2`（Device 与 ReadingsOf 同时在飞）、V07 读下游 `ctx.Deadline` 是否设置且剩余 `≤250ms` 并回 504、V09 读 `CancelSeen()≥1`（观察到 `ctx.Err()==context.Canceled`）、V06 用 `pollUntil`（5s/50ms）等 goroutine 收回；无 `time.Since` 阈值比较、无 sleep 定时判定，慢机/噪声不翻转红绿；本机连跑 5 次同结果（见 `evidence/calibrated_5runs.txt`）。
- 交付内容不含真实生产数据、无凭据、无第三方素材（全部原创，见 `PROVENANCE.md`）。
