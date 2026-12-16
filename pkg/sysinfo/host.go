package sysinfo

import (
	"context"
	"math"
	"runtime"
	"strconv"
	"strings"
)

// HostInfo 描述宿主机的基本信息。
type HostInfo struct {
	Hostname      string
	Distribution  string
	Kernel        string
	Architecture  string
	LogicalCPUs   int
	UptimeSeconds float64
	LoadAverage   []float64
}

// Host 读取主机名、发行版、内核、架构、在线时长和平均负载。
func (p *Probe) Host(ctx context.Context) (HostInfo, error) {
	if err := ctx.Err(); err != nil {
		return HostInfo{}, err
	}
	var fields []string
	for _, path := range []string{"etc/hostname", "etc/os-release", "proc/sys/kernel/osrelease", "proc/uptime", "proc/loadavg", "proc/stat"} {
		s, err := p.read(path)
		if err != nil {
			return HostInfo{}, err
		}
		fields = append(fields, strings.TrimSpace(s))
	}
	return parseHost(fields)
}

func parseHost(f []string) (HostInfo, error) {
	var distribution string
	for line := range strings.Lines(f[1]) {
		if value, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
			distribution = strings.Trim(strings.TrimSpace(value), "\"")
		}
	}
	uptime := strings.Fields(f[3])
	loads := strings.Fields(f[4])
	cores := strings.Count(f[5], "\ncpu")
	if len(uptime) == 0 || len(loads) < 3 || cores == 0 || distribution == "" || f[0] == "" || f[2] == "" {
		return HostInfo{}, errInvalid
	}
	var values []float64
	for _, v := range append(loads[:3:3], uptime[0]) {
		n, err := strconv.ParseFloat(v, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
			return HostInfo{}, errInvalid
		}
		values = append(values, n)
	}
	return HostInfo{
		Hostname:      f[0],
		Distribution:  distribution,
		Kernel:        f[2],
		Architecture:  runtime.GOARCH,
		LogicalCPUs:   cores,
		UptimeSeconds: values[3],
		LoadAverage:   values[:3],
	}, nil
}
