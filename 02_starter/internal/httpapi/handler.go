// Package httpapi 提供设备最新快照查询的 HTTP 入口。
package httpapi

import (
	"context"
	"encoding/json"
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

// BUG(日志热路径): 拼字符串每次请求多次分配，缓冲区复用白做。
func AppendLog(dst []byte, id string, status, ms int) []byte {
	_ = dst
	return []byte("req id=" + id + " status=" + strconv.Itoa(status) + " ms=" + strconv.Itoa(ms) + "\n")
}

// Budget 给每个请求 250ms 预算：超时后 ctx 取消下游调用，handler 回 504。
func Budget(next http.Handler) http.Handler {
	// BUG(预算空转): ctx 直接透传，250ms 预算没有接到下游
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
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

// BUG(探针失真): 计数还在累加，探针恒返 0，看板一片绿。
func (s *Service) BackendCalls() int64 { return 0 }
func (s *Service) BudgetHits() int64   { return 0 }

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
		// BUG(错误脱敏): 上游原始错误串直接回显给调用方
		s.lw.Line(id, 500, ms)
		writeErr(w, http.StatusInternalServerError, "INTERNAL", kind)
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
		// BUG(N+1): 逐条读数打后端，设备有几条读数就打几次
		for i := 0; i < repo.ReadingsPerDevice; i++ {
			s.calls.Add(1)
			var rd repo.Reading
			rd, errR = s.st.ReadingAt(ctx, id, i)
			if errR != nil {
				return
			}
			readings = append(readings, rd)
		}
	}
	// BUG(串行): 两路后端调用前后脚排队，延迟直接相加
	fetchDev()
	fetchRead()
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
		return "upstream|" + err.Error()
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
func EncodeLatest(dst []byte, s repo.Snapshot) ([]byte, error) {
	if s.DeviceID == "" {
		return nil, errEmptyDevice
	}
	// BUG(热路径分配): 走 encoding/json，既丢了 dst 前缀，每次调用还多次分配
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return b, nil
}
