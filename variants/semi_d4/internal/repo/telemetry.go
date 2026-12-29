// Package repo 是设备遥测查询服务背后的时序库访问层（本仓内为可注入延迟与故障的模拟后端）。
package repo

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// 后端返回的哨兵错误。ErrBackend 的文案是内部细节，不得出现在 HTTP 响应体里。
var (
	ErrNotFound = errors.New("device not found")
	ErrBackend  = errors.New("tsdb shard 3 refused connection at 10.0.0.9:9090")
)

// ReadingsPerDevice 是每台设备的读数条数（后端保证每台设备固定这么多条）。
const ReadingsPerDevice = 4

var metrics = []string{"temp", "hum", "bat", "sig"}

// Reading 是一条指标读数。
type Reading struct {
	Metric string `json:"metric"`
	Value  int    `json:"value"`
	Seq    int    `json:"seq"`
}

// Device 是设备元信息。
type Device struct {
	ID       string
	Site     string
	Readings int
}

// Snapshot 是接口最终返回的整单快照（count/total/max 由服务端按读数算出）。
type Snapshot struct {
	DeviceID string    `json:"device"`
	Site     string    `json:"site"`
	Count    int       `json:"count"`
	Total    int       `json:"total"`
	Max      int       `json:"max"`
	Readings []Reading `json:"readings"`
}

// Store 模拟时序库：每次调用都走一次「网络」，延时由 SetDelay 注入。
type Store struct {
	mu        sync.Mutex
	devices   map[string]Device
	readings  map[string][]Reading
	delay     time.Duration
	faults    map[string]bool
	devCalls  atomic.Int64
	readCalls atomic.Int64
	cancels   atomic.Int64

	// 以下五个是确定性观测量：断言只读它们，不读墙钟耗时。
	inFlight   atomic.Int64 // 当前在飞的后端调用数
	peakFlight atomic.Int64 // 观测到的最大同时在飞数（并发度）
	cancelSeen atomic.Int64 // 观察到 ctx.Err()==context.Canceled 的次数
	dlSeen     atomic.Int64 // 观察到下游 ctx 带 deadline 的调用次数
	dlMaxRem  atomic.Int64 // 观察到的最长剩余预算（纳秒）
}

// key 生成 DEV-0007 形式的设备号。
func key(i int) string {
	s := strconv.Itoa(i)
	for len(s) < 4 {
		s = "0" + s
	}
	return "DEV-" + s
}

// NewStore 造 n 台设备，每台 ReadingsPerDevice 条读数，取值由下标确定（可复算）。
func NewStore(n int) *Store {
	s := &Store{
		devices:  make(map[string]Device, n),
		readings: make(map[string][]Reading, n),
		delay:    2 * time.Millisecond,
		faults:   make(map[string]bool),
	}
	for i := 1; i <= n; i++ {
		id := key(i)
		s.devices[id] = Device{ID: id, Site: "站 " + strconv.Itoa(i), Readings: ReadingsPerDevice}
		rs := make([]Reading, 0, ReadingsPerDevice)
		for k := 1; k <= ReadingsPerDevice; k++ {
			rs = append(rs, Reading{Metric: metrics[k-1], Value: 20*k + (i*3+k)%11, Seq: k})
		}
		s.readings[id] = rs
	}
	return s
}

// SetDelay 设置单次后端调用耗时。
func (s *Store) SetDelay(d time.Duration) {
	s.mu.Lock()
	s.delay = d
	s.mu.Unlock()
}

// SetFault 让某台设备的读数读取返回后端故障（元信息读取不受影响）。
func (s *Store) SetFault(id string) {
	s.mu.Lock()
	s.faults[id] = true
	s.mu.Unlock()
}

func (s *Store) DeviceCalls() int64 { return s.devCalls.Load() }
func (s *Store) ReadCalls() int64   { return s.readCalls.Load() }
func (s *Store) Cancels() int64     { return s.cancels.Load() }

// InFlight 返回当前在飞的后端调用数。
func (s *Store) InFlight() int64 { return s.inFlight.Load() }

// PeakInFlight 返回观测到的最大同时在飞调用数：≥2 即证明两路后端调用真的重叠。
func (s *Store) PeakInFlight() int64 { return s.peakFlight.Load() }

// CancelSeen 返回观察到 ctx.Err()==context.Canceled 的后端调用次数。
func (s *Store) CancelSeen() int64 { return s.cancelSeen.Load() }

// DeadlineSeen 返回观察到下游 ctx 带 deadline 的调用次数，以及其中最长的一次剩余预算。
func (s *Store) DeadlineSeen() (int64, time.Duration) {
	return s.dlSeen.Load(), time.Duration(s.dlMaxRem.Load())
}

// enter 记一次在飞并维护并发峰值，返回的函数用于退出时回减。
func (s *Store) enter() func() {
	n := s.inFlight.Add(1)
	for {
		p := s.peakFlight.Load()
		if n <= p || s.peakFlight.CompareAndSwap(p, n) {
			break
		}
	}
	return func() { s.inFlight.Add(-1) }
}

// noteCtx 记下下游 ctx 的 deadline 观察量：是否设置、剩余预算多少。
func (s *Store) noteCtx(ctx context.Context) {
	if dl, ok := ctx.Deadline(); ok {
		s.dlSeen.Add(1)
		rem := time.Until(dl).Nanoseconds()
		for {
			cur := s.dlMaxRem.Load()
			if rem <= cur || s.dlMaxRem.CompareAndSwap(cur, rem) {
				break
			}
		}
	}
}

// wait 模拟一次后端往返；ctx 取消时记一次 cancels 并返回 ctx 的错误。
func (s *Store) wait(ctx context.Context) error {
	done := s.enter()
	defer done()
	s.noteCtx(ctx)
	s.mu.Lock()
	d := s.delay
	s.mu.Unlock()
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		s.cancels.Add(1)
		if ctx.Err() == context.Canceled {
			s.cancelSeen.Add(1)
		}
		return ctx.Err()
	}
}

// Device 读设备元信息（一次往返）。
func (s *Store) Device(ctx context.Context, id string) (Device, error) {
	s.devCalls.Add(1)
	if err := s.wait(ctx); err != nil {
		return Device{}, err
	}
	s.mu.Lock()
	d, ok := s.devices[id]
	s.mu.Unlock()
	if !ok {
		return Device{}, ErrNotFound
	}
	return d, nil
}

// ReadingsOf 一次往返取回整台设备的全部读数（批量接口，参考解走这里）。
func (s *Store) ReadingsOf(ctx context.Context, id string) ([]Reading, error) {
	s.readCalls.Add(1)
	if err := s.wait(ctx); err != nil {
		return nil, err
	}
	s.mu.Lock()
	fault := s.faults[id]
	rs, ok := s.readings[id]
	s.mu.Unlock()
	if fault {
		return nil, ErrBackend
	}
	if !ok {
		return nil, ErrNotFound
	}
	out := make([]Reading, len(rs))
	copy(out, rs)
	return out, nil
}

// ReadingAt 一次往返只取第 idx 条读数（逐条接口，N+1 写法走这里）。
func (s *Store) ReadingAt(ctx context.Context, id string, idx int) (Reading, error) {
	s.readCalls.Add(1)
	if err := s.wait(ctx); err != nil {
		return Reading{}, err
	}
	s.mu.Lock()
	fault := s.faults[id]
	rs, ok := s.readings[id]
	s.mu.Unlock()
	if fault {
		return Reading{}, ErrBackend
	}
	if !ok || idx < 0 || idx >= len(rs) {
		return Reading{}, ErrNotFound
	}
	return rs[idx], nil
}
