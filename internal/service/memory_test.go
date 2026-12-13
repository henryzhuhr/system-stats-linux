package service

import "testing"

func TestMemoryAndSwap(t *testing.T) {
	m, err := parseMemory("MemTotal: 8 kB\nMemAvailable: 2 kB\nCached: 1 kB\nSwapTotal: 4 kB\nSwapFree: 2 kB\n")
	if err != nil || m.Used != 6144 || m.Usage != 75 || m.SwapUsed != 2048 || m.SwapUsage == nil || *m.SwapUsage != 50 {
		t.Fatal(m, err)
	}
	if _, err := parseMemory("MemTotal: 1 kB"); err == nil {
		t.Fatal("accepted incomplete data")
	}
}
