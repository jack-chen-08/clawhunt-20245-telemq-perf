// 设备最新快照查询服务的入口。
//
// 用法：go run ./cmd/api -addr 127.0.0.1:8080 -devices 40
package main

import (
	"flag"
	"log"
	"net/http"

	"telemq/internal/httpapi"
	"telemq/internal/repo"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "监听地址")
	n := flag.Int("devices", 40, "模拟后端里的设备台数")
	flag.Parse()

	st := repo.NewStore(*n)
	lw := httpapi.NewLogWriter()
	svc := httpapi.NewService(st, lw)

	log.Printf("telemq listening on %s devices=%d", *addr, *n)
	if err := http.ListenAndServe(*addr, svc.Handler()); err != nil {
		log.Fatal(err)
	}
}
