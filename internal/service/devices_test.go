package service

import "testing"

func TestDeviceAvailability(t *testing.T) {
	root := t.TempDir()
	fixture(t, root, "drm/card0/device/gpu_busy_percent", "0")
	fixture(t, root, "drm/card0-HDMI-A-1/status", "connected")
	fixture(t, root, "power_supply/BAT0/type", "Battery")
	fixture(t, root, "power_supply/BAT0/status", "Charging")
	fixture(t, root, "power_supply/BAT0/capacity", "72")
	fixture(t, root, "bluetooth/hci0/power/runtime_status", "active")
	for kind, name := range map[string]string{"gpu": "card0", "battery": "BAT0", "bluetooth": "hci0"} {
		v, err := devices(root, kind)
		if err != nil {
			t.Fatal(err)
		}
		d := v.(map[string]device)
		if len(d) != 1 {
			t.Fatal(kind)
		}
		switch kind {
		case "gpu":
			if d[name].Percent == nil || *d[name].Percent != 0 {
				t.Fatal(kind)
			}
		case "battery":
			if *d[name].Percent != 72 || d[name].State != "Charging" {
				t.Fatal(kind)
			}
		case "bluetooth":
			if d[name].State != "active" {
				t.Fatal(kind)
			}
		}
	}
}
