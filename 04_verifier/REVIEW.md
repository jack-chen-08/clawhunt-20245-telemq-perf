# 复核记录（04_verifier · 20245 · 2026-12-29）

对象：`04_verifier/verifier_test.go`（15 条顶层断言，6 处 `t.Run` 子项）与 `04_verifier/run_verifier.py`。

## 指纹（`evidence/06_review.txt` 实测）

```
92d5d2ad71675de39d5ba944197cbaad0048b9bd920fd2712e7c2c440707d316  04_verifier/verifier_test.go
0332b1a19f60920343be138b317fa12bb1ce36273cdaa8fd0dae5c4915f3660f  04_verifier/run_verifier.py
```

## 设计复核要点

1. 断言按题面 7 缺陷分组，一组只咬一处，不做「一断言吃多缺陷」的耦合写法（对照表见 `rubric.md`、`01_requirement/AC.md` 落地对照）。
2. 性能口径用确定性量：后端调用数（`DeviceCalls`/`ReadCalls`）、`AllocsPerRun`、超预算次数（`BudgetHits`），墙钟只作为预算上限的兜底断言（余量 ≥ 100ms）。
3. 不绑实现细节：不检查字段序（`alt_1` 改字段序仍 15/15）、不检查同步原语（`alt_2` 用 chan 同步仍 15/15）、不检查是否每请求 `make`。
4. 注入方式只读交付包：`run_verifier.py` 把目标工程拷到临时目录再拷入 `verifier_test.go`，不改包内文件。
5. 稳定性：同一目标连跑两次输出逐字相同（`evidence/05_env.txt`，`same=True`）。

## 复跑

```
cd 04_verifier && TARGET=../03_reference python3 run_verifier.py   # 15 passed / 0 failed, exit 0
cd 04_verifier && TARGET=../02_starter   python3 run_verifier.py   # 4 passed / 11 failed, exit 1
```
