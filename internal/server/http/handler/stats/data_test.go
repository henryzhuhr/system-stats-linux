package stats

import (
	"encoding/json"
	"testing"

	"system-stats-linux/pkg/sysinfo"
)

func ptr[T any](v T) *T { return &v }

func TestModuleDataJSON(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{
			name: "host",
			value: sysinfo.HostInfo{
				Hostname: "demo", Distribution: "Example", Kernel: "6.1", Architecture: "amd64",
				LogicalCPUs: 4, UptimeSeconds: 12.5, LoadAverage: []float64{0.1, 0.2, 0.3},
			},
			want: `{"hostname":"demo","distribution":"Example","kernel":"6.1","architecture":"amd64","logical_cpus":4,"uptime_seconds":12.5,"load_average":[0.1,0.2,0.3]}`,
		},
		{
			name: "cpu",
			value: map[string]sysinfo.CPUStats{
				"cpu": {UsagePercent: ptr(12.5), UserPercent: ptr(5.0)},
			},
			want: `{"cpu":{"usage_percent":12.5,"user_percent":5,"nice_percent":null,"system_percent":null,"idle_percent":null,"iowait_percent":null,"irq_percent":null,"softirq_percent":null,"steal_percent":null}}`,
		},
		{
			name: "disk",
			value: map[string]sysinfo.DiskStats{
				"sda": {ReadBytesPerSecond: ptr(2560.0), BusyPercent: ptr(40.0)},
			},
			want: `{"sda":{"read_bytes_per_second":2560,"write_bytes_per_second":null,"read_iops":null,"write_iops":null,"busy_percent":40}}`,
		},
		{
			name: "network",
			value: map[string]sysinfo.NetworkStats{
				"eth0": {
					RXBytesPerSecond: ptr(100.0), TXBytesPerSecond: ptr(25.0),
					RXBytes: 200, TXBytes: 50, RXErrors: 1, TXErrors: 2, RXDropped: 3, TXDropped: 4, State: "up",
				},
			},
			want: `{"eth0":{"rx_bytes_per_second":100,"tx_bytes_per_second":25,"rx_bytes":200,"tx_bytes":50,"rx_errors":1,"tx_errors":2,"rx_dropped":3,"tx_dropped":4,"state":"up"}}`,
		},
		{
			name: "memory",
			value: sysinfo.MemoryInfo{
				Cached: 1, SwapTotal: 2, SwapUsed: 1, SwapUsage: ptr(50.0),
				Total: 10, Available: 4, Used: 6, Usage: 60,
			},
			want: `{"cached_bytes":1,"swap_total_bytes":2,"swap_used_bytes":1,"swap_usage_percent":50,"total_bytes":10,"available_bytes":4,"used_bytes":6,"usage_percent":60}`,
		},
		{
			name: "sensor",
			value: map[string]sysinfo.Sensor{
				"s": {Group: "cpu", Label: "x", Unit: "°C", Value: ptr(42.5), Status: "ok"},
			},
			want: `{"s":{"group":"cpu","label":"x","unit":"°C","value":42.5,"status":"ok"}}`,
		},
		{
			name: "device",
			value: map[string]sysinfo.Device{
				"card0": {Percent: ptr(0), State: "active"},
			},
			want: `{"card0":{"percent":0,"state":"active"}}`,
		},
		{
			name: "filesystem",
			value: map[string]sysinfo.Filesystem{
				"/": {
					Type: "ext4", TotalBytes: 10, UsedBytes: 7, AvailableBytes: 3,
					UsagePercent: ptr(70.0), InodeUsagePercent: ptr(10.0),
				},
				"/denied": {Type: "xfs", Status: "denied"},
			},
			want: `{"/":{"available_bytes":3,"inode_usage_percent":10,"total_bytes":10,"type":"ext4","usage_percent":70,"used_bytes":7},"/denied":{"status":"denied","type":"xfs"}}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(moduleData(tc.value))
			if err != nil {
				t.Fatal(err)
			}
			if string(raw) != tc.want {
				t.Fatalf("got %s\nwant %s", raw, tc.want)
			}
		})
	}
	if moduleData(nil) != nil {
		t.Fatal("nil module data changed")
	}
}
