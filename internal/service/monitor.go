package service

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"system-stats-linux/pkg/sysinfo"
)

const (
	// sampleTimeoutDivisor 是单次采样超时相对于采样间隔的除数。
	sampleTimeoutDivisor = 2
	// maxSampleTimeout 是单次采样等待所有模块的最长时间。
	maxSampleTimeout = 2 * time.Second
	// staleIntervalCount 是快照超过多少个采样间隔后视为过期。
	staleIntervalCount = 2
)

type Status struct {
	At    time.Time `json:"sampled_at"`
	State string    `json:"status"`
}
type Snapshot struct {
	At       time.Time         `json:"sampled_at"`
	Interval float64           `json:"interval_seconds"`
	Data     map[string]any    `json:"data"`
	Modules  map[string]Status `json:"modules"`
	Stale    bool              `json:"stale"`
}
type Point struct {
	Status
	Data any `json:"data"`
}

// Reader 读取采样缓存，实现必须支持并发查询。
type Reader interface {
	// Latest 返回最近一次快照；尚无快照时返回 false。
	Latest() (Snapshot, bool)
	// History 按采样时间升序返回 module 在保留期内 [from, to) 的样本；from 或 to
	// 为零值时忽略对应边界，未知模块或无效范围返回错误。
	History(module string, from, to time.Time) ([]Point, error)
}

type collector func(context.Context) (any, error)
type worker struct {
	collect collector
	busy    chan struct{}
}
type Monitor struct {
	interval, retention time.Duration
	workers             map[string]worker
	mu                  sync.RWMutex
	ring                []Snapshot
	next, count         int
}

func New(root string, interval, retention time.Duration, modules, exclude []string) (*Monitor, error) {
	excluded := make([]string, 0, len(exclude)+1)
	excluded = append(excluded, "lo")
	excluded = append(excluded, exclude...)
	probe := sysinfo.New(sysinfo.Options{Root: root, Exclude: excluded})
	all := map[string]collector{
		"sensors":    wrapCollector(probe.Sensors),
		"memory":     wrapCollector(probe.Memory),
		"host":       wrapCollector(probe.Host),
		"cpu":        wrapCollector(probe.CPU),
		"network":    wrapCollector(probe.Network),
		"disk":       wrapCollector(probe.Disk),
		"filesystem": wrapCollector(probe.Filesystems),
		"gpu":        wrapCollector(probe.GPU),
		"battery":    wrapCollector(probe.Battery),
		"bluetooth":  wrapCollector(probe.Bluetooth),
	}
	if interval <= 0 || retention < interval || retention/interval > 10000 {
		return nil, errors.New("invalid history capacity")
	}
	m := &Monitor{interval: interval, retention: retention, workers: map[string]worker{}, ring: make([]Snapshot, 1+(retention-1)/interval)}
	for _, name := range modules {
		if all[name] == nil {
			return nil, errors.New("unknown module")
		}
		m.workers[name] = worker{all[name], make(chan struct{}, 1)}
	}
	if len(m.workers) == 0 {
		return nil, errors.New("no modules enabled")
	}
	return m, nil
}

func wrapCollector[T any](fn func(context.Context) (T, error)) collector {
	return func(ctx context.Context) (any, error) {
		v, err := fn(ctx)
		if err != nil {
			return nil, err
		}
		return v, nil
	}
}

func (m *Monitor) Sample() {
	now := time.Now()
	s := Snapshot{At: now.UTC(), Interval: m.interval.Seconds(), Modules: map[string]Status{}, Data: map[string]any{}}
	type result struct {
		name   string
		value  any
		status Status
	}
	results := make(chan result, len(m.workers))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	timer := time.NewTimer(min(m.interval/sampleTimeoutDivisor, maxSampleTimeout))
	defer timer.Stop()
	for name, w := range m.workers {
		s.Modules[name] = Status{s.At, "timeout"}
		s.Data[name] = nil
		// One outstanding read per module, even when a filesystem hangs.
		select {
		case w.busy <- struct{}{}:
		default:
			continue
		}
		go func(name string, w worker) {
			v, err := w.collect(ctx)
			state := "ok"
			if err != nil {
				v = nil
				state = "error"
				if errors.Is(err, os.ErrPermission) {
					state = "denied"
				} else if errors.Is(err, os.ErrNotExist) || errors.Is(err, errors.ErrUnsupported) {
					state = "unsupported"
				}
			}
			<-w.busy
			results <- result{name, v, Status{time.Now().UTC(), state}}
		}(name, w)
	}
	for range m.workers {
		select {
		case r := <-results:
			s.Modules[r.name] = r.status
			s.Data[r.name] = r.value
		case <-timer.C:
			m.record(s)
			return
		}
	}
	m.record(s)
}

func (m *Monitor) record(s Snapshot) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ring[m.next] = s
	m.next = (m.next + 1) % len(m.ring)
	m.count = min(m.count+1, len(m.ring))
}

// Latest implements [Reader.Latest].
func (m *Monitor) Latest() (Snapshot, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.count == 0 {
		return Snapshot{}, false
	}
	s := m.ring[(m.next+len(m.ring)-1)%len(m.ring)]
	s.Stale = time.Since(s.At) > staleIntervalCount*m.interval
	return s, true
}

// History implements [Reader.History].
func (m *Monitor) History(module string, from, to time.Time) ([]Point, error) {
	if _, ok := m.workers[module]; !ok || (!to.IsZero() && !from.Before(to)) {
		return nil, errors.New("invalid module or range")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	points := []Point{}
	cutoff := time.Now().Add(-m.retention)
	for i := m.count; i > 0; i-- {
		s := m.ring[(m.next+len(m.ring)-i)%len(m.ring)]
		status := s.Modules[module]
		if status.At.Before(cutoff) || status.At.Before(from) || (!to.IsZero() && !status.At.Before(to)) {
			continue
		}
		points = append(points, Point{status, s.Data[module]})
	}
	return points, nil
}
