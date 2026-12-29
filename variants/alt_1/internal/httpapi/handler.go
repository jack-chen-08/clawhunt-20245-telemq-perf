// Package httpapi 提供设备最新快照查询的 HTTP 入口。
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"telemq/internal/repo"
)

// 链路预算：入口一次给足 250ms，下游按 ctx 收敛。
const budget = 250 * time.Millisecond

// LogWriter 用 sync.Pool 复用缓冲区，热路径不新建字节切片。
type LogWriter struct {
	mu    sync.Mutex
	lines []string
	pool  sync.Pool
}

func NewLogWriter() *LogWriter {
	return &LogWriter{pool: sync.Pool{New: func() any {
		b := make([]byte, 0, 128)
		return &b
	}}}
}

func (w *LogWriter) Line(id string, status, ms int) {
	p := w.pool.Get().(*[]byte)
	buf := AppendLog((*p)[:0], id, status, ms)
	w.mu.Lock()
	w.lines = append(w.lines, string(buf))
	w.mu.Unlock()
	w.pool.Put(p)
}

func (w *LogWriter) Lines() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]string(nil), w.lines...)
}

// AppendLog 是热路径拼日志：只用 append / strconv，不产生分配。
func AppendLog(dst []byte, id string, status, ms int) []byte {
	dst = append(dst, "req id="...)
	dst = append(dst, id...)
	dst = append(dst, " status="...)
	dst = strconv.AppendInt(dst, int64(status), 10)
	dst = append(dst, " ms="...)
	dst = strconv.AppendInt(dst, int64(ms), 10)
	dst = append(dst, '\n')
	return dst
}

// Budget 给每个请求 250ms 预算：超时后 ctx 取消下游调用，handler 回 504。
func Budget(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), budget)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Service 是设备快照查询服务：对外只暴露调用计数与预算命中数两个探针。
type Service struct {
	st         *repo.Store
	lw         *LogWriter
	calls      atomic.Int64
	budgetHits atomic.Int64
	bufPool    sync.Pool
}

func NewService(st *repo.Store, lw *LogWriter) *Service {
	return &Service{st: st, lw: lw, bufPool: sync.Pool{New: func() any {
		b := make([]byte, 0, 256)
		return &b
	}}}
}

func (s *Service) BackendCalls() int64 { return s.calls.Load() }
func (s *Service) BudgetHits() int64   { return s.budgetHits.Load() }

func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/devices/", s.handleLatest)
	mux.HandleFunc("/devices", s.handleBase)
	return Budget(mux)
}

func (s *Service) handleBase(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "")
		return
	}
	writeErr(w, http.StatusBadRequest, "BAD_ID", "")
}

func (s *Service) handleLatest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/devices/")
	if !strings.HasSuffix(rest, "/latest") {
		writeErr(w, http.StatusBadRequest, "BAD_ID", "")
		return
	}
	id := strings.TrimSuffix(rest, "/latest")
	if id == "" || strings.Contains(id, "/") {
		writeErr(w, http.StatusBadRequest, "BAD_ID", "")
		return
	}
	start := time.Now()
	snap, kind := s.load(r.Context(), id)
	ms := int(time.Since(start).Milliseconds())
	switch kind {
	case "":
		s.lw.Line(id, 200, ms)
		s.writeSnap(w, http.StatusOK, snap)
	case "notfound":
		s.lw.Line(id, 404, ms)
		writeErr(w, http.StatusNotFound, "NOT_FOUND", id)
	case "deadline":
		s.budgetHits.Add(1)
		s.lw.Line(id, 504, ms)
		writeErr(w, http.StatusGatewayTimeout, "DEADLINE_EXCEEDED", id)
	default:
		s.lw.Line(id, 502, ms)
		writeErr(w, http.StatusBadGateway, "UPSTREAM_FAILED", id)
	}
}

// load 并发取设备元信息与整批读数（两路各算一次后端调用），再按契约归并错误。
func (s *Service) load(ctx context.Context, id string) (repo.Snapshot, string) {
	var dev repo.Device
	var readings []repo.Reading
	var errD, errR error
	fetchDev := func() {
		s.calls.Add(1)
		dev, errD = s.st.Device(ctx, id)
	}
	fetchRead := func() {
		s.calls.Add(1)
		readings, errR = s.st.ReadingsOf(ctx, id)
	}
	// 等价写法：用带缓冲 channel 收两路结果，不用 WaitGroup
	done := make(chan struct{}, 2)
	go func() { fetchDev(); done <- struct{}{} }()
	go func() { fetchRead(); done <- struct{}{} }()
	<-done
	<-done
	if kind := classify(ctx, errD, errR); kind != "" {
		return repo.Snapshot{}, kind
	}
	snap := repo.Snapshot{
		DeviceID: dev.ID,
		Site:     dev.Site,
		Count:    len(readings),
		Readings: readings,
	}
	for _, rd := range readings {
		snap.Total += rd.Value
		if rd.Value > snap.Max {
			snap.Max = rd.Value
		}
	}
	return snap, ""
}

// classify 把后端错误收敛成四种出口：200 / 404 / 504 / 502。
func classify(ctx context.Context, errD, errR error) string {
	for _, err := range [2]error{errD, errR} {
		if err == nil {
			continue
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "deadline"
		}
		if errors.Is(err, repo.ErrNotFound) {
			return "notfound"
		}
		return "upstream"
	}
	return ""
}

func (s *Service) writeSnap(w http.ResponseWriter, status int, snap repo.Snapshot) {
	p := s.bufPool.Get().(*[]byte)
	buf, err := EncodeLatest((*p)[:0], snap)
	if err != nil {
		s.bufPool.Put(p)
		_, _ = w.Write([]byte("{\"code\":\"ENCODE_ERROR\"}\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(buf)
	s.bufPool.Put(p)
}

func writeErr(w http.ResponseWriter, status int, code, id string) {
	buf := make([]byte, 0, 96)
	buf = append(buf, `{"code":`...)
	buf = appendString(buf, code)
	buf = append(buf, `,"id":`...)
	buf = appendString(buf, id)
	buf = append(buf, '}', '\n')
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(buf)
}

func appendString(dst []byte, s string) []byte {
	dst = append(dst, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"', '\\':
			dst = append(dst, '\\', c)
		default:
			dst = append(dst, c)
		}
	}
	return append(dst, '"')
}

var errEmptyDevice = errors.New("snapshot has empty device id")

// EncodeLatest 把快照按固定字段序追加到 dst 尾部（不覆盖已有前缀），热路径零分配。
func appendIntPlain(dst []byte, v int) []byte {
	if v < 0 {
		dst = append(dst, '-')
		v = -v
	}
	if v == 0 {
		return append(dst, '0')
	}
	var tmp [20]byte
	i := len(tmp)
	for v > 0 {
		i--
		tmp[i] = byte('0' + v%10)
		v /= 10
	}
	return append(dst, tmp[i:]...)
}

// EncodeLatest（等价实现：字段序不同，数字用自写累加器）。
func EncodeLatest(dst []byte, s repo.Snapshot) ([]byte, error) {
	if s.DeviceID == "" {
		return nil, errEmptyDevice
	}
	dst = append(dst, `{"site":`...)
	dst = appendString(dst, s.Site)
	dst = append(dst, `,"device":`...)
	dst = appendString(dst, s.DeviceID)
	dst = append(dst, `,"max":`...)
	dst = appendIntPlain(dst, s.Max)
	dst = append(dst, `,"total":`...)
	dst = appendIntPlain(dst, s.Total)
	dst = append(dst, `,"count":`...)
	dst = appendIntPlain(dst, s.Count)
	dst = append(dst, `,"readings":[`...)
	for i, rd := range s.Readings {
		if i > 0 {
			dst = append(dst, ',')
		}
		dst = append(dst, `{"seq":`...)
		dst = appendIntPlain(dst, rd.Seq)
		dst = append(dst, `,"metric":`...)
		dst = appendString(dst, rd.Metric)
		dst = append(dst, `,"value":`...)
		dst = appendIntPlain(dst, rd.Value)
		dst = append(dst, '}')
	}
	dst = append(dst, ']', '}', '\n')
	return dst, nil
}
