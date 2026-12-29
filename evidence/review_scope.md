# 范围复核（G1 · scope_reviewed 凭据）

- 复核人：梁文倩（no2 · 本包主笔自审，依内部「免互审」流程裁定（各自主笔自审））
- 复核批次：定稿批次（本包不声明绝对日期；时间轴以 RUN_LOG 顺序为准）
- 对象：`evidence/manifest.json` 的 8 条 criteria（C01 回归契约 + C02–C08 对应题面 7 处缺陷 P1–P7）
- 复核要点：
  1. `01_requirement/需求说明.md` 列出的 7 处缺陷 P1–P7 各对应一条 criterion（C02–C08），一条不多一条不少；
  2. 每条 criterion 的 requirement 与需求说明原文同义，无扩张、无自造门槛；
  3. 回归组 C01 用 `TestR_Contract`（6 个 `t.Run` 子项，覆盖 200 字段集 / 404 / 400 / 405），全量跑，不抽样；
  4. 无复合 AC：每条 criterion 都由单一 `go test` 断言（或断言对）判定，未发现歧义项（无 UNKNOWN）；
  5. 每条 criterion 的 evidence 指向 `evidence/four_state_summary.txt` / `evidence/review_*.md` / `evidence/manifest.json` 之一，均可复跑核对。
- 结论：范围台账与需求一致，签 `scope_reviewed`。
