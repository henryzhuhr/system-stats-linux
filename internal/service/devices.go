package service

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type device struct {
	Percent *int   `json:"percent"`
	State   string `json:"state"`
}

func devices(root, kind string) (any, error) {
	out := map[string]device{}
	class := map[string]string{"gpu": "drm", "battery": "power_supply", "bluetooth": "bluetooth"}[kind]
	dir := filepath.Join(root, "sys/class", class)
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, e := range entries {
		n := e.Name()
		path := filepath.Join(dir, n)
		var d device
		var raw string
		switch kind {
		case "gpu":
			if !strings.HasPrefix(n, "card") || strings.Contains(n, "-") {
				continue
			}
			raw = attr(path, "device/gpu_busy_percent")
			d.State = attr(path, "device/power/runtime_status")
		case "battery":
			if attr(path, "type") != "Battery" {
				continue
			}
			raw = attr(path, "capacity")
			d.State = attr(path, "status")
		case "bluetooth":
			if !strings.HasPrefix(n, "hci") || strings.Contains(n, ":") {
				continue
			}
			d.State = attr(path, "power/runtime_status")
		}
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 && v <= 100 {
			d.Percent = &v
		}
		out[n] = d
	}
	return out, nil
}
