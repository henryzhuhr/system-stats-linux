package sysinfo

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

// kilobyteBytes 是 /proc/meminfo 中 kB 单位对应的字节数。
const kilobyteBytes = 1024

// MemoryInfo 描述主机内存和交换空间用量。
type MemoryInfo struct {
	Cached    uint64
	SwapTotal uint64
	SwapUsed  uint64
	SwapUsage *float64
	Total     uint64
	Available uint64
	Used      uint64
	Usage     float64
}

// Memory 读取 /proc/meminfo，返回内存和交换空间用量。
func (p *Probe) Memory(ctx context.Context) (MemoryInfo, error) {
	if err := ctx.Err(); err != nil {
		return MemoryInfo{}, err
	}
	data, err := p.read("proc/meminfo")
	if err != nil {
		return MemoryInfo{}, err
	}
	return parseMemory(data)
}

func parseMemory(data string) (MemoryInfo, error) {
	values := map[string]uint64{}
	invalid := errors.New("invalid proc memory data")
	for line := range strings.Lines(data) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		switch fields[0] {
		case "MemTotal:", "MemAvailable:", "Cached:", "SwapTotal:", "SwapFree:":
		default:
			continue
		}
		if len(fields) != 3 || fields[2] != "kB" {
			return MemoryInfo{}, invalid
		}
		n, err := strconv.ParseUint(fields[1], 10, 54)
		if err != nil {
			return MemoryInfo{}, invalid
		}
		values[fields[0]] = n * kilobyteBytes
	}
	total, available := values["MemTotal:"], values["MemAvailable:"]
	if len(values) != 5 || values["SwapFree:"] > values["SwapTotal:"] || total == 0 || available > total {
		return MemoryInfo{}, invalid
	}
	used := total - available
	swap := values["SwapTotal:"]
	swapUsed := swap - values["SwapFree:"]
	return MemoryInfo{
		Cached:    values["Cached:"],
		SwapTotal: swap,
		SwapUsed:  swapUsed,
		SwapUsage: percent(swapUsed, swap),
		Total:     total,
		Available: available,
		Used:      used,
		Usage:     percentScale * float64(used) / float64(total),
	}, nil
}

func percent(n, total uint64) *float64 {
	if total == 0 {
		return nil
	}
	p := percentScale * float64(n) / float64(total)
	return &p
}
