# 02_starter · telemq 初始工程（未修）

```bash
go build ./... && go vet ./...
go run ./cmd/api -addr 127.0.0.1:8245 -devices 40
curl -s 127.0.0.1:8245/devices/DEV-0007/latest
```

- 功能对、性能不达标：7 处缺陷均在 `internal/httpapi/handler.go`（`grep -n BUG`）。
- 自测：`cd ../04_verifier && TARGET=../02_starter python3 run_verifier.py`
- 改完把 `FIX_LOG.md` 填满。
