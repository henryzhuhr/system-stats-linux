package sysinfo

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// cpuCounterCount 是 /proc/stat CPU 行中用于计算使用率的计数器数量。
	cpuCounterCount = 8
	// minCPUFields 是合法 CPU 行至少包含的字段数，含开头的名称字段。
	minCPUFields = cpuCounterCount + 1
	// minNetworkFields 是 /proc/net/dev 每行至少包含的字段数。
	minNetworkFields = 16
	// minDiskFields 是 /proc/diskstats 每行至少包含的字段数。
	minDiskFields = 14
	// diskByteRateCount 是磁盘指标中字节速率字段的数量，位于速率列表开头。
	diskByteRateCount = 2
	// diskReadBytesIndex 是磁盘速率字段中读取字节数的索引。
	diskReadBytesIndex = 0
	// diskWriteBytesIndex 是磁盘速率字段中写入字节数的索引。
	diskWriteBytesIndex = 1
	// diskReadIOPSIndex 是磁盘速率字段中读取 IOPS 的索引。
	diskReadIOPSIndex = 2
	// diskWriteIOPSIndex 是磁盘速率字段中写入 IOPS 的索引。
	diskWriteIOPSIndex = 3
	// diskBusyIndex 是磁盘忙碌时间占比在速率字段中的索引。
	diskBusyIndex = 4
	// networkRateCount 是网络指标中速率字段的数量。
	networkRateCount = 2
	// networkCounterCount 是网络指标中累计计数器输出的数量。
	networkCounterCount = 6
	// sectorBytes 是 /proc/diskstats 中扇区计数对应的字节数。
	sectorBytes = 512
	// percentScale 是百分比换算的基数。
	percentScale = 100
	// diskBusyMillisPerPercent 将每秒毫秒数折算为忙碌百分比时的除数。
	diskBusyMillisPerPercent = 10
)

// CPUStats 描述一次采样中某个 CPU 的利用率；尚无可用基线时百分比字段为 nil。
type CPUStats struct {
	UsagePercent   *float64
	UserPercent    *float64
	NicePercent    *float64
	SystemPercent  *float64
	IdlePercent    *float64
	IOWaitPercent  *float64
	IRQPercent     *float64
	SoftIRQPercent *float64
	StealPercent   *float64
}

// DiskStats 描述一次采样中某个磁盘的速率和忙碌度；尚无可用基线时速率为 nil。
type DiskStats struct {
	ReadBytesPerSecond  *float64
	WriteBytesPerSecond *float64
	ReadIOPS            *float64
	WriteIOPS           *float64
	BusyPercent         *float64
}

// NetworkStats 描述一个网络接口的累计计数、速率和状态；尚无可用基线时速率为 nil。
type NetworkStats struct {
	RXBytesPerSecond *float64
	TXBytesPerSecond *float64
	RXBytes          uint64
	TXBytes          uint64
	RXErrors         uint64
	TXErrors         uint64
	RXDropped        uint64
	TXDropped        uint64
	State            string
}

// CPU 读取 /proc/stat，返回各逻辑 CPU 及汇总行的使用率。
func (p *Probe) CPU(ctx context.Context) (map[string]CPUStats, error) {
	p.cpuRate.mu.Lock()
	defer p.cpuRate.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := p.read("proc/stat")
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cur, err := parse("cpu", data, p.skip)
	if err != nil {
		return nil, err
	}
	result := make(map[string]CPUStats, len(cur))
	for name, v := range cur {
		result[name] = cpuMetrics(v, p.cpuRate.prev[name])
	}
	p.cpuRate.prev, p.cpuRate.at = cur, now
	return result, nil
}

// Disk 读取 /proc/diskstats 和 /sys/block，返回物理磁盘的速率和忙碌度。
func (p *Probe) Disk(ctx context.Context) (map[string]DiskStats, error) {
	p.diskRate.mu.Lock()
	defer p.diskRate.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := p.read("proc/diskstats")
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cur, err := parse("disk", data, p.skip)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(p.root, "sys/block")); err != nil {
		return nil, err
	}
	seconds := now.Sub(p.diskRate.at).Seconds()
	result := make(map[string]DiskStats, len(cur))
	for name, v := range cur {
		// Partitions and virtual devices lack a physical device link.
		if _, err := os.Stat(filepath.Join(p.root, "sys/block", name, "device")); err != nil {
			if !os.IsNotExist(err) {
				return nil, err
			}
			delete(cur, name)
			continue
		}
		result[name] = diskMetrics(v, p.diskRate.prev[name], seconds)
	}
	p.diskRate.prev, p.diskRate.at = cur, now
	return result, nil
}

// Network 读取 /proc/net/dev 和 /sys/class/net，返回各接口的计数、速率和状态。
func (p *Probe) Network(ctx context.Context) (map[string]NetworkStats, error) {
	p.networkRate.mu.Lock()
	defer p.networkRate.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := p.read("proc/net/dev")
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cur, err := parse("network", data, p.skip)
	if err != nil {
		return nil, err
	}
	seconds := now.Sub(p.networkRate.at).Seconds()
	result := make(map[string]NetworkStats, len(cur))
	for name, v := range cur {
		values := networkMetrics(v, p.networkRate.prev[name], seconds)
		state, err := os.ReadFile(filepath.Join(p.root, "sys/class/net", name, "operstate")) // #nosec G304 -- 路径由调用方提供的宿主机根目录和内核网卡名拼接。
		if os.IsNotExist(err) {
			delete(cur, name)
			continue
		}
		if err != nil {
			return nil, err
		}
		values.State = strings.TrimSpace(string(state))
		result[name] = values
	}
	p.networkRate.prev, p.networkRate.at = cur, now
	return result, nil
}

type counters map[string][]uint64

func parse(kind, data string, skip map[string]bool) (counters, error) {
	out := counters{}
	for line := range strings.Lines(data) {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		var name string
		var raw []string
		switch kind {
		case "cpu":
			if !strings.HasPrefix(f[0], "cpu") {
				continue
			}
			if len(f) < minCPUFields {
				return nil, errInvalid
			}
			name, raw = f[0], f[1:minCPUFields]
		case "network":
			left, right, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			name = strings.TrimSpace(left)
			f = strings.Fields(right)
			if len(f) < minNetworkFields {
				return nil, errInvalid
			}
			raw = []string{f[0], f[8], f[2], f[10], f[3], f[11]}
		case "disk":
			if len(f) < minDiskFields {
				return nil, errInvalid
			}
			name = f[2]
			raw = []string{f[5], f[9], f[3], f[7], f[12]}
		}
		if kind != "cpu" && skip[name] {
			continue
		}
		vals := make([]uint64, len(raw))
		for i, v := range raw {
			n, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return nil, errInvalid
			}
			vals[i] = n
		}
		out[name] = vals
	}
	if kind == "cpu" && out["cpu"] == nil {
		return nil, errInvalid
	}
	return out, nil
}

func delta(cur, prev []uint64) []uint64 {
	if len(prev) != len(cur) {
		return nil
	}
	d := make([]uint64, len(cur))
	for i, v := range cur {
		if v < prev[i] {
			return nil
		}
		d[i] = v - prev[i]
	}
	return d
}

func cpuMetrics(v, prev []uint64) CPUStats {
	d := delta(v, prev)
	if len(d) != cpuCounterCount {
		return CPUStats{}
	}
	var total uint64
	for _, value := range d {
		total += value
	}
	if total == 0 {
		return CPUStats{}
	}
	return CPUStats{
		UsagePercent:   percent(total-d[3]-d[4], total),
		UserPercent:    percent(d[0], total),
		NicePercent:    percent(d[1], total),
		SystemPercent:  percent(d[2], total),
		IdlePercent:    percent(d[3], total),
		IOWaitPercent:  percent(d[4], total),
		IRQPercent:     percent(d[5], total),
		SoftIRQPercent: percent(d[6], total),
		StealPercent:   percent(d[7], total),
	}
}

func diskMetrics(v, prev []uint64, seconds float64) DiskStats {
	d := delta(v, prev)
	if len(d) < diskBusyIndex+1 || seconds <= 0 {
		return DiskStats{}
	}
	rate := func(i int) *float64 {
		n := float64(d[i]) / seconds
		if i < diskByteRateCount {
			n *= sectorBytes
		}
		if i == diskBusyIndex {
			n = min(percentScale, n/diskBusyMillisPerPercent)
		}
		return &n
	}
	return DiskStats{
		ReadBytesPerSecond:  rate(diskReadBytesIndex),
		WriteBytesPerSecond: rate(diskWriteBytesIndex),
		ReadIOPS:            rate(diskReadIOPSIndex),
		WriteIOPS:           rate(diskWriteIOPSIndex),
		BusyPercent:         rate(diskBusyIndex),
	}
}

func networkMetrics(v, prev []uint64, seconds float64) NetworkStats {
	var out NetworkStats
	if len(v) >= networkCounterCount {
		out.RXBytes = v[0]
		out.TXBytes = v[1]
		out.RXErrors = v[2]
		out.TXErrors = v[3]
		out.RXDropped = v[4]
		out.TXDropped = v[5]
	}
	if d := delta(v, prev); len(d) >= networkRateCount && seconds > 0 {
		rx := float64(d[0]) / seconds
		tx := float64(d[1]) / seconds
		out.RXBytesPerSecond = &rx
		out.TXBytesPerSecond = &tx
	}
	return out
}
