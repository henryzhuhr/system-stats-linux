package service

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Sensor struct {
	Group  string   `json:"group"`
	Label  string   `json:"label"`
	Unit   string   `json:"unit"`
	Value  *float64 `json:"value"`
	Status string   `json:"status"`
}

func attr(dir, name string) string {
	b, _ := os.ReadFile(filepath.Join(dir, name))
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

func sensors(root string) (any, error) {
	out := map[string]Sensor{}
	add := func(dir, file, driver, label string) {
		base := strings.TrimSuffix(file, "_input")
		group, unit, scale := sensorGroup(driver, label), "°C", 1000.0
		if strings.HasPrefix(base, "fan") {
			group, unit, scale = "fan", "RPM", 1
		}
		if label == "" {
			label = base
		}
		reading := Sensor{Group: group, Label: driver + " · " + label, Unit: unit, Status: "error"}
		raw, err := os.ReadFile(filepath.Join(dir, file))
		n, parseErr := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 32)
		if os.IsPermission(err) {
			reading.Status = "denied"
		} else if err == nil && parseErr == nil && attr(dir, base+"_fault") != "1" && attr(dir, base+"_enable") != "0" {
			v := float64(n) / scale
			if (unit == "RPM" && v >= 0) || (unit == "°C" && v >= -273.15 && v <= 300) {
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
