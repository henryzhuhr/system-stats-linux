package sysinfo

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	// sensorMilliScale 是将 sysfs 毫度读数换算为摄氏度的除数。
	sensorMilliScale = 1000.0
	// minTemperatureC 是温度读数的下限，即绝对零度。
	minTemperatureC = -273.15
	// maxTemperatureC 是温度读数的上限，用于过滤明显异常的驱动值。
	maxTemperatureC = 300
)

// Sensor 描述一个温度或风扇通道的读数。
type Sensor struct {
	Group  string
	Label  string
	Unit   string
	Value  *float64
	Status string
}

func attr(dir, name string) string {
	b, _ := os.ReadFile(filepath.Join(dir, name)) // #nosec G304 -- 路径由调用方提供的宿主机根目录和 sysfs 名称拼接。
	return strings.TrimSpace(string(b))
}

func sensorGroup(driver, label string) string {
	s := strings.ToLower(driver + " " + label)
	for _, g := range []struct {
		key     string
		matches []string
	}{
		{"memory", []string{"dimm", "ddr", "dram", "spd5118", "jc42", "sodimm"}},
		{"gpu", []string{"gpu", "nouveau", "radeon", "i915", "nvidia"}},
		{"cpu", []string{"cpu", "coretemp", "k10temp", "zenpower", "k8temp", "x86_pkg", "core ", "package id"}},
		{"disk", []string{"nvme", "drivetemp", "ssd", "hdd"}},
	} {
		for _, token := range g.matches {
			if strings.Contains(s, token) {
				return g.key
			}
		}
	}
	return "other"
}

var channel = regexp.MustCompile(`^(temp|fan)[0-9]+_input$`)

// Sensors 读取 hwmon 和 thermal 暴露的温度与风扇通道。
func (p *Probe) Sensors(ctx context.Context) (map[string]Sensor, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return sensors(p.root)
}

func sensors(root string) (map[string]Sensor, error) {
	out := map[string]Sensor{}
	add := func(dir, file, driver, label string) {
		base := strings.TrimSuffix(file, "_input")
		group, unit, scale := sensorGroup(driver, label), "°C", sensorMilliScale
		if strings.HasPrefix(base, "fan") {
			group, unit, scale = "fan", "RPM", 1
		}
		if label == "" {
			label = base
		}
		reading := Sensor{Group: group, Label: driver + " · " + label, Unit: unit, Status: "error"}
		raw, err := os.ReadFile(filepath.Join(dir, file)) // #nosec G304 -- 路径由调用方提供的宿主机根目录和 sysfs 名称拼接。
		n, parseErr := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 32)
		if os.IsPermission(err) {
			reading.Status = "denied"
		} else if err == nil && parseErr == nil && attr(dir, base+"_fault") != "1" && attr(dir, base+"_enable") != "0" {
			v := float64(n) / scale
			if (unit == "RPM" && v >= 0) || (unit == "°C" && v >= minTemperatureC && v <= maxTemperatureC) {
				reading.Value = &v
				reading.Status = "ok"
			}
		}
		out[driver+":"+filepath.Base(dir)+":"+base] = reading
	}
	hw := filepath.Join(root, "sys/class/hwmon")
	entries, err := os.ReadDir(hw)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	drivers := map[string]bool{}
	for _, entry := range entries {
		dir := filepath.Join(hw, entry.Name())
		driver := attr(dir, "name")
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			if !channel.MatchString(f.Name()) {
				continue
			}
			add(dir, f.Name(), driver, attr(dir, strings.TrimSuffix(f.Name(), "_input")+"_label"))
			if strings.HasPrefix(f.Name(), "temp") {
				drivers[driver] = true
			}
		}
	}
	thermal := filepath.Join(root, "sys/class/thermal")
	zones, err := os.ReadDir(thermal)
	if len(out) == 0 && err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	for _, z := range zones {
		if !strings.HasPrefix(z.Name(), "thermal_zone") {
			continue
		}
		dir := filepath.Join(thermal, z.Name())
		driver := attr(dir, "type")
		if drivers[driver] || driver == "x86_pkg_temp" && drivers["coretemp"] {
			continue
		}
		add(dir, "temp", driver, z.Name())
	}
	return out, nil
}
