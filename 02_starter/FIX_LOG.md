# FIX_LOG · telemq（初始工程，待修）

7 处缺陷都在 `internal/httpapi/handler.go`，`grep -n BUG` 可定位。
修完请在下面逐行填满：改的文件:函数 / 对应现象 / **用哪个可观测的量证明**。

| 现象 | 改动位置 | 证明用的量 |
| --- | --- | --- |
| P1 单请求 5 次后端调用 |  |  |
| P2 140ms 延迟下耗时 701ms |  |  |
| P3 400ms 延迟回 200 而非 504 |  |  |
| P4 EncodeLatest 2.00 allocs 且丢 dst 前缀 |  |  |
| P5 AppendLog 2.00 allocs |  |  |
| P6 探针恒返 0 |  |  |
| P7 故障回 500 并泄漏内网串 |  |  |

自测：`cd 04_verifier && TARGET=../02_starter python3 run_verifier.py`（期望 15/15，exit 0）
