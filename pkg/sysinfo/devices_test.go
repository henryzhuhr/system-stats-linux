package sysinfo

import (
	"context"
	"testing"
)

func TestDeviceAvailability(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "drm/card0/device/gpu_busy_percent", "0")
	fixture(t, root, "drm/card0-HDMI-A-1/status", "connected")
	fixture(t, root, "power_supply/BAT0/type", "Battery")
	fixture(t, root, "power_supply/BAT0/status", "Charging")
	fixture(t, root, "power_supply/BAT0/capacity", "72")
	fixture(t, root, "bluetooth/hci0/power/runtime_status", "active")
	p := New(Options{Root: root})
	for kind, get := range map[string]func(context.Context) (map[string]Device, error){
		"gpu": p.GPU, "battery": p.Battery, "bluetooth": p.Bluetooth,
	} {
		v, err := get(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if len(v) != 1 {
			t.Fatal(kind)
		}
		switch kind {
		case "gpu":
			if d := v["card0"]; d.Percent == nil || *d.Percent != 0 {
				t.Fatal(kind)
			}
		case "battery":
			if d := v["BAT0"]; d.Percent == nil || *d.Percent != 72 || d.State != "Charging" {
				t.Fatal(kind)
			}
		case "bluetooth":
			if v["hci0"].State != "active" {
				t.Fatal(kind)
			}
		}
	}
}
