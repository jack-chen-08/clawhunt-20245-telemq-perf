# 权利/隐私复核（G4 · rights_privacy_reviewed 凭据）

- 复核人：梁文倩（no2 · 本包主笔自审，依内部「免互审」流程裁定（各自主笔自审））
- 复核批次：定稿批次（本包不声明绝对日期；时间轴以 RUN_LOG 顺序为准）
- 对象：`05_license/`、`RIGHTS.md`、`SOURCES.md` 与全包文本类文件
- 复核要点：
  1. `05_license/LICENSE`（MIT）＋ `05_license/来源说明.md` 有代码与素材授权说明（合成数据、自写代码）；
  2. 全包离线扫包 `python3 <四态母版>/scripts/preflight.py .` → hold=0 review=0 CLEAR（无宿主绝对路径、无未替换占位符、无临时标记）；
  3. 不含真实个人信息、账号凭证、密钥或内网地址；`RIGHTS.md` 声明的合成地址 `10.0.0.9` 仅出现在故障注入里，供 P7 脱敏断言使用，非真实主机；
  4. 素材均为合成（`README.md` / `PROVENANCE.md` / `01_requirement/需求说明.md` 已披露），无第三方图片、字体、商标；
  5. `RIGHTS.md` 的 A/B 只勾一行（B 本单原创合成），`SOURCES.md` 只引结论不重写。
- 结论：权利与隐私面可交付，签 `rights_privacy_reviewed`。
