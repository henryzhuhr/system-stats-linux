package service

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

var errInvalid = errors.New("invalid host metrics")

func parseHost(f []string) (any, error) {
	var distro string
	for line := range strings.Lines(f[1]) {
		if value, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
			distro = strings.Trim(strings.TrimSpace(value), "\"")
		}
	}
	uptime := strings.Fields(f[3])
	loads := strings.Fields(f[4])
	cores := strings.Count(f[5], "\ncpu")
	if len(uptime) == 0 || len(loads) < 3 || cores == 0 || distro == "" || f[0] == "" || f[2] == "" {
		return nil, errInvalid
	}
	var vals []float64
	for _, v := range append(loads[:3:3], uptime[0]) {
		n, e := strconv.ParseFloat(v, 64)
		if e != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
			return nil, errInvalid
		}
		vals = append(vals, n)
	}
	return map[string]any{"hostname": f[0], "distribution": distro, "kernel": f[2], "architecture": runtime.GOARCH, "logical_cpus": cores, "uptime_seconds": vals[3], "load_average": vals[:3]}, nil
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
			if len(f) < 9 {
				return nil, errInvalid
			}
			name, raw = f[0], f[1:9]
		case "network":
			left, right, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			name = strings.TrimSpace(left)
			f = strings.Fields(right)
			if len(f) < 16 {
				return nil, errInvalid
			}
			raw = []string{f[0], f[8], f[2], f[10], f[3], f[11]}
		case "disk":
			if len(f) < 14 {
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
			n, e := strconv.ParseUint(v, 10, 64)
			if e != nil {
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
func metrics(kind string, v, prev []uint64, seconds float64) map[string]any {
	d := delta(v, prev)
	result := map[string]any{}
	if kind == "cpu" {
		var total uint64
		for _, x := range d {
			total += x
		}
		if total == 0 {
			d = make([]uint64, 8)
		}
		result["usage_percent"] = percent(total-d[3]-d[4], total)
		for i, key := range []string{"user", "nice", "system", "idle", "iowait", "irq", "softirq", "steal"} {
			result[key+"_percent"] = percent(d[i], total)
		}
		return result
	}
	keys := []string{"read_bytes_per_second", "write_bytes_per_second", "read_iops", "write_iops", "busy_percent"}
	if kind == "network" {
		keys = []string{"rx_bytes_per_second", "tx_bytes_per_second"}
		for i, key := range []string{"rx_bytes", "tx_bytes", "rx_errors", "tx_errors", "rx_dropped", "tx_dropped"} {
			result[key] = v[i]
		}
	}
	for i, key := range keys {
		result[key] = nil
		if d == nil || seconds <= 0 {
			continue
		}
		n := float64(d[i]) / seconds
		if kind == "disk" {
			if i < 2 {
				n *= 512
			}
			if i == 4 {
				n = min(100, n/10)
			}
		}
		result[key] = n
	}
	return result
}
func rates(root, kind string, skip map[string]bool) collector {
	var prev counters
	var at time.Time
	path := map[string]string{"cpu": "stat", "disk": "diskstats", "network": "net/dev"}[kind]
	return func() (any, error) {
		data, e := os.ReadFile(filepath.Join(root, "proc", path))
		if e != nil {
			return nil, e
		}
		now := time.Now()
		cur, e := parse(kind, string(data), skip)
		if e != nil {
			return nil, e
		}
		result := map[string]any{}
		if kind == "disk" {
			if _, err := os.Stat(filepath.Join(root, "sys/block")); err != nil {
				return nil, err
			}
		}
		for name, v := range cur {
			if kind == "disk" {
				// Partitions and virtual devices lack a physical device link.
				if _, err := os.Stat(filepath.Join(root, "sys/block", name, "device")); err != nil {
					if !os.IsNotExist(err) {
						return nil, err
					}
					delete(cur, name)
					continue
				}
			}
			values := metrics(kind, v, prev[name], now.Sub(at).Seconds())
			if kind == "network" {
				state, err := os.ReadFile(filepath.Join(root, "sys/class/net", name, "operstate"))
				if os.IsNotExist(err) {
					delete(cur, name)
					continue
				}
				if err != nil {
					return nil, err
				}
				values["state"] = strings.TrimSpace(string(state))
			}
			result[name] = values
		}
		prev, at = cur, now
		return result, nil
	}
}
