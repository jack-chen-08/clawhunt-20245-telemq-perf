# 来源说明（SOURCES.md · B5 · 20245）

## 位置映射（四件在仓根，01–05 编号不动）

| 本文件提到 | 本包实际位置 |
|---|---|
| 需求原文 | `01_requirement/需求说明.md` |
| 验收清单 | `01_requirement/AC.md`（AC1–AC5 逐条对照） |
| starter | `02_starter/` |
| 参考解 | `03_reference/` |
| 评测脚本 | `04_verifier/` |
| 权属 / 版权 | `RIGHTS.md`（包根）＋ `05_license/` |
| 证据 | `evidence/` |

## 需求逐条来源

| 需求原文（AC 片段） | 出处类型 | 具体来源（文件 / 依据） |
|---|---|---|
| AC1 一道完整的「Go 微服务·性能优化」题：任务说明、初始 workspace、参考解、verifier 齐全 | 客户原需求（平台题面）+ 自拟设计 | `01_requirement/REQ.md` 原文摘录；`01_requirement/需求说明.md` 成稿 |
| AC2 环境能独立启动并稳定复现 | 客户原需求 | `01_requirement/AC.md` AC2；实测 `evidence/05_env.txt` |
| AC3 verifier 独立设计复核，含功能/回归/正确性 | 客户原需求 | `01_requirement/AC.md` AC3；`04_verifier/rubric.md`、`04_verifier/REVIEW.md` |
| AC4 不完整实现与规避测试不通过，不同正确实现均通过 | 客户原需求 | `01_requirement/AC.md` AC4；`evidence/04_matrix.txt` |
| AC5 附来源与授权说明 | 客户原需求 | `01_requirement/AC.md` AC5；`RIGHTS.md`、`05_license/`、`PROVENANCE.md` |
| P1–P7 七处缺陷口径 | 自拟设计（按题面「热路径」主题拆解） | `01_requirement/需求说明.md` 缺陷表；`02_starter/internal/httpapi/handler.go` 的 `BUG(...)` 注释 |

## 素材与数据

| 文件/目录 | 性质 | 来源 | 是否合成 |
|---|---|---|---|
| `02_starter/**` | 起始代码（含 7 处缺陷） | 本团队原创 | 是 |
| `03_reference/**` | 参考实现（含 `starter_to_reference.diff`） | 本团队原创 | 是 |
| `variants/alt_1`、`alt_2` | 等价实现（不同写法） | 本团队原创 | 是 |
| `variants/semi_d1..d7` | 半成品实现（各留一处缺陷） | 本团队原创 | 是 |
| `mutants/cheat_1`、`cheat_2` | 规避解（打掉断言用） | 本团队原创 | 是 |
| `04_verifier/**` | 评测脚本（15 条断言） | 本团队原创（独立于参考解设计，见 REVIEW.md） | 是 |
| 设备与读数 fixture（`DEV-0001..DEV-0040`，4 条读数） | 样例数据 | 本团队按设备序号确定性合成（`internal/repo/telemetry.go`） | 是 |

## 第三方内容

| 组件 / 素材 | 版本 | 许可证 | 来源 URL | 是否允许用于训练 |
|---|---|---|---|---|
| 无（仅 Go 标准库 + Python 标准库，见 `RIGHTS.md`） | — | — | — | 是 |

- 第三方内容 **0 项**（无第三方源码、图片、字体、数据集）。
- 完整哈希清单：`evidence/SHA256SUMS.txt`（`python3 scripts/gen_sha256sums.py . --check` 可复验）。
- 来源性质结论：**见同目录 `RIGHTS.md` 的 A/B 勾选块**（B 本单原创合成；不在此重复表述）。
