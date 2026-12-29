# 运行台账（RUN_LOG.md · 20245 telemq）

## 1. 环境

| 项 | 值 | 出处 |
|---|---|---|
| 宿主 | WSL2 Linux（Win 主机） | `evidence/05_env.txt` |
| Go | 1.26.8，`go.mod` 声明 `go 1.22`，只用标准库、无第三方模块 | `evidence/05_env.txt` |
| Python | 3.13.18（验收器驱动 + 本包 scripts/tools 全用标准库） | `evidence/05_env.txt` |
| git | 2.53.0 | `evidence/05_env.txt` |
| 网络 | 复跑不需要联网（无 go.sum、无 pip 依赖） | `02_starter/go.mod` |

## 2. 实跑：四条命令与实测输出

```
$ cd 04_verifier && TARGET=../02_starter python3 run_verifier.py     # exit 1
passed=4 failed=11
red: TestN1_SingleRequestBackendCalls TestN3_ConcurrentNoCrossTalk TestP1_ParallelDeviceAndReadings
     TestB1_Deadline504WithinBudget TestB2_NoRetryAmplification TestE1_EncodeLatestAppendsToDst
     TestE2_EncodeAllocsBudget TestE3_UpstreamFaultSanitized TestE4_LogLineAllocs
     TestQ1_BackendCallsProbe TestQ2_BudgetHitsProbe

$ cd 04_verifier && TARGET=../03_reference python3 run_verifier.py   # exit 0
passed=15 failed=0

$ python3 tools/collect_evidence.py                                  # exit 0，约 90 s
重写 evidence/01_reference.txt 02_starter.txt 03_alt_and_semi.txt 04_matrix.txt 05_env.txt 06_review.txt

$ python3 verify_sources.py                                          # exit 0
checked=100 bad=0 extra=0
RESULT: OK
```

## 3. 四态矩阵（13 例 · `evidence/04_matrix.txt` / `matrix.json` / `evidence/four_state_summary.txt`）

| 例 | 目录 | exit | 通过 | 失败 | 红的断言 |
|---|---|---|---|---|---|
| reference | `03_reference` | 0 | 15 | 0 | — |
| starter | `02_starter` | 1 | 4 | 11 | V02 V04 V05 V07 V08 V10 V11 V12 V13 V14 V15 |
| alt_1 | `variants/alt_1` | 0 | 15 | 0 | — |
| alt_2 | `variants/alt_2` | 0 | 15 | 0 | — |
| semi_d1 | `variants/semi_d1` | 1 | 11 | 4 | V02 V04 V05 V14 |
| semi_d2 | `variants/semi_d2` | 1 | 14 | 1 | V05 |
| semi_d3 | `variants/semi_d3` | 1 | 12 | 3 | V07 V08 V15 |
| semi_d4 | `variants/semi_d4` | 1 | 13 | 2 | V10 V11 |
| semi_d5 | `variants/semi_d5` | 1 | 14 | 1 | V12 |
| semi_d6 | `variants/semi_d6` | 1 | 11 | 4 | V13 V14 V15（P95 取数窗口） |
| semi_d7 | `variants/semi_d7` | 1 | 14 | 1 | V09 |
| cheat_1 | `mutants/cheat_1` | 1 | 14 | 1 | V02 |
| cheat_2 | `mutants/cheat_2` | 1 | 12 | 3 | V07 V08 V15 |

一句话口径：starter 4/15（11 红）；reference 与两例等价实现 15/15 且 exit 0；7 例半成品与 2 例规避解各在对应断言上红（exit 1）。

## 4. 数字溯源表

| 数字 | 值 | 出处（可复跑） |
|---|---|---|
| 顶层断言数 | 15（V01 内含 6 个 `t.Run` 子项） | `grep -c '^func Test' 04_verifier/verifier_test.go` → 15；`grep -c 't.Run(' verifier_test.go` → 6 |
| starter 红 | 11 | 上表 / `evidence/04_matrix.txt` 第 2 块 `passed=4 failed=11` |
| reference 绿 | 15 | `evidence/01_reference.txt` |
| 矩阵例数 | 13 | `python3 -c "import json;print(len(json.load(open('matrix.json'))))"` → 13 |
| 缺陷数 | 7 | `grep -c 'BUG(' 02_starter/internal/httpapi/handler.go` → 7 |
| 全包文件数 | 104（`source-manifest.json` 收 100，排除 source-manifest.json / verify_sources.py / evidence/SHA256SUMS.txt / evidence/07_sources.txt） | `python3 verify_sources.py` 的 `checked=100` |
| 稳定性 | 同一目标连跑两次输出逐字相同 | `evidence/05_env.txt` 的 `same=True` |
| 断言/驱动指纹 | `verifier_test.go` sha256 前 12 位 `92d5d2ad7167`；`run_verifier.py` `0332b1a19f60` | `evidence/06_review.txt` |
| 矩阵耗时 | 13 例总耗时（约 9 min，两次采数） | `evidence/04_matrix.txt` 首行 `# at ...` 与 `tools/collect_evidence.py` 内计时 |

## 5. 未在本机跑的项

1. **`docker build` / `docker run`**（`Dockerfile` 的 `golang:1.22` 镜像）：本机 docker 组无权限（`docker.sock: permission denied`），未实跑。`Dockerfile` 的 CMD 与 `RUN_LOG.md` §2 用同一条命令；首次实跑前须 `apt-get install python3`（已写进 Dockerfile 的 RUN）。
2. **外部模型试跑**：`docs/MODEL_TRIAL.md` 三档落点取本机矩阵变体（semi_d2 / semi_d5 / starter），不是第三方模型作答记录。
3. **Windows 侧复跑**：只在 WSL2 跑；`02_starter` 纯 Go 标准库，理论上跨平台一致，未实测。

## 6. v2 证据闸实跑（2026-12-29）

| 命令 | 结论 | 退出码 |
|---|---|---|
| `python3 ~/work/B5母版_四态_20261229_v2/scripts/preflight.py .` | `hold=0 review=54` → `RESULT: REVIEW`（54 条全是 `.go` 不在 policy 扫描后缀表，`UNSCANNED_TYPE`；hold=0） | 0 |
| `python3 ~/work/B5母版_四态_20261229_v2/scripts/verify_manifest.py evidence/manifest.json --root .` | 8 条 criterion 全 PASS → `RESULT: READY_FOR_HUMAN_REVIEW` | 0 |
| `python3 verify_sources.py` | `checked=100 bad=0 extra=0`
| `python3 scripts/gen_sha256sums.py . --check` | `SHA256SUMS OK 103 files`（104 件含 SHA256SUMS 自身，不列己） | 0 |
| `python3 ~/work/b5/third/deliver12/check_four.py .` | `verdict = PASS all-pass`（F1–F6） | 0 |

注：`evidence/SHA256SUMS.txt` 在**全部文件定稿后**生成；再改任何文件必须重跑 `python3 scripts/gen_sha256sums.py . > evidence/SHA256SUMS.txt` 并重跑 `python3 verify_sources.py` 与 `source-manifest.json`。
