# 复核记录（04_verifier · 20245 · 定稿批次）

对象：`04_verifier/verifier_test.go`（15 条顶层断言，6 处 `t.Run` 子项）与 `04_verifier/run_verifier.py`。

## 指纹（`evidence/06_review.txt` 实测）

```
92d5d2ad71675de39d5ba944197cbaad0048b9bd920fd2712e7c2c440707d316  04_verifier/verifier_test.go
0332b1a19f60920343be138b317fa12bb1ce36273cdaa8fd0dae5c4915f3660f  04_verifier/run_verifier.py
```

## 设计复核要点

1. 断言按题面 7 缺陷分组，一组只咬一处，不做「一断言吃多缺陷」的耦合写法（对照表见 `rubric.md`、`01_requirement/AC.md` 落地对照）。
2. 性能口径全部是确定性观测量，没有任何耗时比较：后端调用数（`DeviceCalls`/`ReadCalls`）、`AllocsPerRun`、超预算次数（`BudgetHits`），并发度读 fake backend 原子维护的 `PeakInFlight()`（`≥2` 即两路重叠）、预算读 `DeadlineSeen()`（下游 `ctx.Deadline` 是否设置 + 剩余预算 `100ms < rem ≤ 250ms`）并要 504、取消读 `CancelSeen()`（后端观察到 `ctx.Err()==context.Canceled`）。源码 `grep -c 'time.Since'` = 0；`time.Sleep` 只出现在 `pollUntil`（5s 上限 / 50ms 间隔）里等 goroutine 收尾。
3. 不绑实现细节：不检查字段序（`alt_1` 改字段序仍 15/15）、不检查同步原语（`alt_2` 用 chan 同步仍 15/15）、不检查是否每请求 `make`。
4. 注入方式只读交付包：`run_verifier.py` 把目标工程拷到临时目录再拷入 `verifier_test.go`，不改包内文件。
5. 稳定性：同一目标连跑两次输出逐字相同（`evidence/05_env.txt`，`same=True`）；`03_reference` 连跑 5 次同结果（`evidence/calibrated_5runs.txt`）。
6. 可复现性：判定不读墙钟——注入延迟（140ms / 600ms / 800ms）只撑并发窗口与让 250ms 预算先到，判定读的是 fake backend 记的在飞峰值、`ctx.Deadline` 剩余、`ctx.Err()` 与调用计数，换机器/加负载不翻转红绿。

## 复跑

```
cd 04_verifier && TARGET=../03_reference python3 run_verifier.py   # 15 passed / 0 failed, exit 0
cd 04_verifier && TARGET=../02_starter   python3 run_verifier.py   # 4 passed / 11 failed, exit 1
```
