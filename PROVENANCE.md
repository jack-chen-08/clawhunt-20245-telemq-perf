# 来源台账（PROVENANCE.md · 20245 telemq）

性质结论：本包为**本单原创合成**（`RIGHTS.md` 勾 B）。全部代码、题面、验收器、变体由本团队自产，AI 辅助起草并逐项实测校验；不含任何客户生产项目素材。分发许可：MIT（`05_license/LICENSE`）。

## 逐文件来源

| 文件 / 目录 | 内容 | 来源 | 性质 |
|---|---|---|---|
| `01_requirement/REQ.md` | 平台委托原文摘录（订单 20245 的题面要求） | ClawHunt 订单 20245 需求文本 | 客户委托文本（脱敏摘录） |
| `01_requirement/需求说明.md` | 题面成稿：背景、接口契约、7 处缺陷、验收口径 | 依 REQ.md 自拟设计 | 原创 |
| `01_requirement/AC.md` | AC1–AC5 逐条对照（含落地件） | 依 REQ.md 逐条映射 | 原创 |
| `02_starter/**` | 初始工程，7 处缺陷原样保留（`grep -n BUG`） | 本团队原创 | 原创 |
| `03_reference/**` | 参考解 + `starter_to_reference.diff` | 本团队原创 | 原创 |
| `variants/alt_1`、`alt_2` | 等价实现（改字段序 / 改同步方式），15/15 | 本团队原创（`tools/derive.py` 派生） | 原创 |
| `variants/semi_d1..d7` | 半成品，每例只留一处缺陷 | 本团队原创（`tools/derive.py` 派生） | 原创 |
| `mutants/cheat_1`、`cheat_2` | 规避解（缓存放行 / 探针造假），须红 | 本团队原创（`tools/derive.py` 派生） | 原创 |
| `04_verifier/verifier_test.go`（15 断言） | 判分包 | 本团队原创（`rubric.md`、`REVIEW.md`） | 原创 |
| `04_verifier/run_verifier.py` | 单入口：拷目标→注入测试→`go test -json` | 本团队原创 | 原创 |
| `04_verifier/rubric.md`、`REVIEW.md` | 断言对照表 / 独立复核记录 | 本团队原创 | 原创 |
| `docs/RUBRIC.md`、`BLOCKING_CRITERIA.md`、`MODEL_TRIAL.md` | 判分口径、阻断项、三档试跑落点 | 本团队原创 | 原创 |
| `tools/collect_evidence.py`、`matrix.py`、`derive.py` | 证据收集 / 矩阵 / 派生脚本 | 本团队原创 | 原创 |
| `evidence/**` | 实跑原文、复核签据、`manifest.json`、`SHA256SUMS.txt` | 本机实跑生成（`tools/collect_evidence.py`） | 生成物 |
| `05_license/` | MIT 正文 + 来源说明 | 本团队 | 原创 |
| 设备与读数 fixture（`DEV-0001..0040`，每台 4 条：`temp`/`hum`/`bat`/`sig`） | 样例数据 | `internal/repo/telemetry.go` 按设备序号确定性合成 | 合成 |
| `README.md`、`RUN_LOG.md`、`RIGHTS.md`、`SOURCES.md`、`Dockerfile`、`.dockerignore`、`source-manifest.json`、`verify_sources.py` | 包根说明与合规四件 | 本团队原创 | 原创 |

## 派生链

1. `02_starter` 顶写缺陷（7 处 `BUG(...)` 注释）→ 修成 `03_reference`，diff 存 `03_reference/starter_to_reference.diff`。
2. `tools/derive.py` 从 `03_reference` 派生 `variants/`（2 例等价实现 + 7 例半成品）与 `mutants/`（2 例规避解）。
3. `tools/matrix.py` 跑 13 例 → `matrix.json`；`tools/collect_evidence.py` 生成 `evidence/01..06`。

## 合成与脱敏声明

- 无任何真实企业、真实客户、真实生产数据；`telemq`、`站 N`、`DEV-000N`、`10.0.0.9` 均为虚构。
- `internal/repo/telemetry.go` 的 `SetFault` 只回合成内网地址 `10.0.0.9`，供 P7 脱敏断言（V12）断言「响应体不含内网地址」使用，不是真实主机。
- 全包不含个人隐私、账号凭证、密钥、真实内网地址；无第三方图片 / 字体 / 商标 / 数据集。
- AI 辅助声明：题面、starter、参考解、变体、验收器脚本由 AI 辅助起草，经本机实跑（15 例矩阵）与人工复核后定稿；本包不得对外冒充为真实企业上线系统或真实成交凭证。

## 校验

- 全量哈希：`evidence/SHA256SUMS.txt`（`python3 scripts/gen_sha256sums.py . --check` → `SHA256SUMS OK`）。
- 源码清单：`source-manifest.json`（`python3 verify_sources.py` → `RESULT: OK`，读数落 `evidence/07_sources.txt`）。
