package stats

import "system-stats-linux/pkg/sysinfo"

type hostResponse struct {
	Hostname      string    `json:"hostname"`
	Distribution  string    `json:"distribution"`
	Kernel        string    `json:"kernel"`
	Architecture  string    `json:"architecture"`
	LogicalCPUs   int       `json:"logical_cpus"`
	UptimeSeconds float64   `json:"uptime_seconds"`
	LoadAverage   []float64 `json:"load_average"`
}

type cpuResponse struct {
	UsagePercent   *float64 `json:"usage_percent"`
	UserPercent    *float64 `json:"user_percent"`
	NicePercent    *float64 `json:"nice_percent"`
	SystemPercent  *float64 `json:"system_percent"`
	IdlePercent    *float64 `json:"idle_percent"`
	IOWaitPercent  *float64 `json:"iowait_percent"`
	IRQPercent     *float64 `json:"irq_percent"`
	SoftIRQPercent *float64 `json:"softirq_percent"`
	StealPercent   *float64 `json:"steal_percent"`
}

type diskResponse struct {
	ReadBytesPerSecond  *float64 `json:"read_bytes_per_second"`
	WriteBytesPerSecond *float64 `json:"write_bytes_per_second"`
	ReadIOPS            *float64 `json:"read_iops"`
	WriteIOPS           *float64 `json:"write_iops"`
	BusyPercent         *float64 `json:"busy_percent"`
}

type networkResponse struct {
	RXBytesPerSecond *float64 `json:"rx_bytes_per_second"`
	TXBytesPerSecond *float64 `json:"tx_bytes_per_second"`
	RXBytes          uint64   `json:"rx_bytes"`
	TXBytes          uint64   `json:"tx_bytes"`
	RXErrors         uint64   `json:"rx_errors"`
	TXErrors         uint64   `json:"tx_errors"`
	RXDropped        uint64   `json:"rx_dropped"`
	TXDropped        uint64   `json:"tx_dropped"`
	State            string   `json:"state"`
}

type memoryResponse struct {
	Cached    uint64   `json:"cached_bytes"`
	SwapTotal uint64   `json:"swap_total_bytes"`
	SwapUsed  uint64   `json:"swap_used_bytes"`
	SwapUsage *float64 `json:"swap_usage_percent"`
	Total     uint64   `json:"total_bytes"`
	Available uint64   `json:"available_bytes"`
	Used      uint64   `json:"used_bytes"`
	Usage     float64  `json:"usage_percent"`
}

type sensorResponse struct {
	Group  string   `json:"group"`
	Label  string   `json:"label"`
	Unit   string   `json:"unit"`
	Value  *float64 `json:"value"`
	Status string   `json:"status"`
}

type deviceResponse struct {
	Percent *int   `json:"percent"`
	State   string `json:"state"`
}

// moduleData 将 pkg/sysinfo 的领域数据转换为当前只读接口的响应结构。
func moduleData(value any) any {
	switch v := value.(type) {
	case sysinfo.HostInfo:
		return hostResponse{
			Hostname:      v.Hostname,
			Distribution:  v.Distribution,
			Kernel:        v.Kernel,
			Architecture:  v.Architecture,
			LogicalCPUs:   v.LogicalCPUs,
			UptimeSeconds: v.UptimeSeconds,
			LoadAverage:   v.LoadAverage,
		}
	case map[string]sysinfo.CPUStats:
		out := make(map[string]cpuResponse, len(v))
		for name, item := range v {
			out[name] = cpuResponse{
				UsagePercent:   item.UsagePercent,
				UserPercent:    item.UserPercent,
				NicePercent:    item.NicePercent,
				SystemPercent:  item.SystemPercent,
				IdlePercent:    item.IdlePercent,
				IOWaitPercent:  item.IOWaitPercent,
				IRQPercent:     item.IRQPercent,
				SoftIRQPercent: item.SoftIRQPercent,
				StealPercent:   item.StealPercent,
			}
		}
		return out
	case map[string]sysinfo.DiskStats:
		out := make(map[string]diskResponse, len(v))
		for name, item := range v {
			out[name] = diskResponse{
				ReadBytesPerSecond:  item.ReadBytesPerSecond,
				WriteBytesPerSecond: item.WriteBytesPerSecond,
				ReadIOPS:            item.ReadIOPS,
				WriteIOPS:           item.WriteIOPS,
				BusyPercent:         item.BusyPercent,
			}
		}
		return out
	case map[string]sysinfo.NetworkStats:
		out := make(map[string]networkResponse, len(v))
		for name, item := range v {
			out[name] = networkResponse{
				RXBytesPerSecond: item.RXBytesPerSecond,
				TXBytesPerSecond: item.TXBytesPerSecond,
				RXBytes:          item.RXBytes,
				TXBytes:          item.TXBytes,
				RXErrors:         item.RXErrors,
				TXErrors:         item.TXErrors,
				RXDropped:        item.RXDropped,
				TXDropped:        item.TXDropped,
				State:            item.State,
			}
		}
		return out
	case sysinfo.MemoryInfo:
		return memoryResponse{
			Cached:    v.Cached,
			SwapTotal: v.SwapTotal,
			SwapUsed:  v.SwapUsed,
			SwapUsage: v.SwapUsage,
			Total:     v.Total,
			Available: v.Available,
			Used:      v.Used,
			Usage:     v.Usage,
		}
	case map[string]sysinfo.Sensor:
		out := make(map[string]sensorResponse, len(v))
		for name, item := range v {
			out[name] = sensorResponse{
				Group:  item.Group,
				Label:  item.Label,
				Unit:   item.Unit,
				Value:  item.Value,
				Status: item.Status,
			}
		}
		return out
	case map[string]sysinfo.Filesystem:
		return filesystemData(v)
	case map[string]sysinfo.Device:
		out := make(map[string]deviceResponse, len(v))
		for name, item := range v {
			out[name] = deviceResponse{Percent: item.Percent, State: item.State}
		}
		return out
	default:
		return value
	}
}

func filesystemData(entries map[string]sysinfo.Filesystem) map[string]any {
	out := make(map[string]any, len(entries))
	for mount, entry := range entries {
		if entry.Status != "" {
			out[mount] = map[string]string{"status": entry.Status, "type": entry.Type}
			continue
		}
		out[mount] = map[string]any{
			"type":                entry.Type,
			"total_bytes":         entry.TotalBytes,
			"used_bytes":          entry.UsedBytes,
			"available_bytes":     entry.AvailableBytes,
			"usage_percent":       entry.UsagePercent,
			"inode_usage_percent": entry.InodeUsagePercent,
		}
	}
	return out
}
