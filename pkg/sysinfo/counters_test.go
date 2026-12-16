package sysinfo

import "testing"

func TestRates(t *testing.T) {
	c, err := parse("cpu", "cpu 10 0 10 60 20 0 0 0 5 1", nil)
	if err != nil {
		t.Fatal(err)
	}
	v := c["cpu"]
	cpu := cpuMetrics(v, make([]uint64, len(v)))
	if cpu.UsagePercent == nil || *cpu.UsagePercent != 20 {
		t.Fatal("cpu", cpu)
	}
	if delta(v, nil) != nil || delta(make([]uint64, len(v)), v) != nil {
		t.Fatal("invalid baseline")
	}

	c, err = parse("disk", "8 0 sda 8 0 10 0 6 0 4 0 0 800 0", nil)
	if err != nil {
		t.Fatal(err)
	}
	v = c["sda"]
	disk := diskMetrics(v, make([]uint64, len(v)), 2)
	if disk.ReadBytesPerSecond == nil || *disk.ReadBytesPerSecond != 2560 {
		t.Fatal("disk", disk)
	}

	c, err = parse("network", "eth0: 200 0 0 0 0 0 0 0 50 0 0 0 0 0 0 0", nil)
	if err != nil {
		t.Fatal(err)
	}
	v = c["eth0"]
	network := networkMetrics(v, make([]uint64, len(v)), 2)
	if network.RXBytesPerSecond == nil || *network.RXBytesPerSecond != 100 {
		t.Fatal("network", network)
	}
}
