package sysinfo

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Device 描述一个 GPU、电池或蓝牙适配器的状态。
type Device struct {
	Percent *int
	State   string
}

// GPU 读取 DRM 显卡的负载百分比和运行时状态。
func (p *Probe) GPU(ctx context.Context) (map[string]Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return devices(p.root, "gpu")
}

// Battery 读取电池的电量百分比和充放电状态。
func (p *Probe) Battery(ctx context.Context) (map[string]Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return devices(p.root, "battery")
}

// Bluetooth 读取蓝牙适配器的运行时状态。
func (p *Probe) Bluetooth(ctx context.Context) (map[string]Device, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return devices(p.root, "bluetooth")
}

func devices(root, kind string) (map[string]Device, error) {
	out := map[string]Device{}
	class := map[string]string{"gpu": "drm", "battery": "power_supply", "bluetooth": "bluetooth"}[kind]
	dir := filepath.Join(root, "sys/class", class)
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, e := range entries {
		n := e.Name()
		path := filepath.Join(dir, n)
		var d Device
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
		if v, err := strconv.Atoi(raw); err == nil && v >= 0 && v <= percentScale {
			d.Percent = &v
		}
		out[n] = d
	}
	return out, nil
}
