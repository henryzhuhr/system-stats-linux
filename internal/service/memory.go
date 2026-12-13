package service

import (
	"errors"
	"strconv"
	"strings"
)

type Memory struct {
	Cached    uint64   `json:"cached_bytes"`
	SwapTotal uint64   `json:"swap_total_bytes"`
	SwapUsed  uint64   `json:"swap_used_bytes"`
	SwapUsage *float64 `json:"swap_usage_percent"`
	Total     uint64   `json:"total_bytes"`
	Available uint64   `json:"available_bytes"`
	Used      uint64   `json:"used_bytes"`
	Usage     float64  `json:"usage_percent"`
}

func parseMemory(data string) (*Memory, error) {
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
			return nil, invalid
		}
		n, err := strconv.ParseUint(fields[1], 10, 54)
		if err != nil {
			return nil, invalid
		}
		values[fields[0]] = n * 1024
	}
	total, available := values["MemTotal:"], values["MemAvailable:"]
	if len(values) != 5 || values["SwapFree:"] > values["SwapTotal:"] || total == 0 || available > total {
		return nil, invalid
	}
	used := total - available
	swap := values["SwapTotal:"]
	su := swap - values["SwapFree:"]
	return &Memory{Cached: values["Cached:"], SwapTotal: swap, SwapUsed: su, SwapUsage: percent(su, swap), Total: total, Available: available, Used: used, Usage: 100 * float64(used) / float64(total)}, nil
}

func percent(n, total uint64) *float64 {
	if total == 0 {
		return nil
	}
	p := 100 * float64(n) / float64(total)
	return &p
}
