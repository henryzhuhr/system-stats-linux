package service

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T, root, path, value string) {
	t.Helper()
	p := filepath.Join(root, "sys/class", path)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(value+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestSensors(t *testing.T) {
	root := t.TempDir()
	for path, value := range map[string]string{
		"hwmon/hwmon0/name": "coretemp", "hwmon/hwmon0/temp1_label": "Core 0", "hwmon/hwmon0/temp1_input": "42125", "hwmon/hwmon0/temp2_input": "bad",
		"hwmon/hwmon0/fan1_input": "0", "hwmon/hwmon0/fan2_input": "1200",
		"hwmon/hwmon1/name": "amdgpu", "hwmon/hwmon1/temp1_input": "48000",
		"hwmon/hwmon2/name": "jc42", "hwmon/hwmon2/temp1_input": "39900",
		"thermal/thermal_zone0/type": "board", "thermal/thermal_zone0/temp": "37000",
		"thermal/thermal_zone1/type": "coretemp", "thermal/thermal_zone1/temp": "43000",
	} {
		fixture(t, root, path, value)
	}
	result, err := sensors(root)
	if err != nil {
		t.Fatal(err)
	}
	readings := result.(map[string]Sensor)
	if len(readings) != 7 {
		t.Fatal(len(readings))
	}
	for key, want := range map[string]float64{"coretemp:hwmon0:temp1": 42.125, "coretemp:hwmon0:fan1": 0, "coretemp:hwmon0:fan2": 1200, "board:thermal_zone0:temp": 37} {
		v := readings[key]
		if v.Value == nil || *v.Value != want {
			t.Fatal(key, v)
		}
	}
	if readings["coretemp:hwmon0:temp2"].Value != nil || readings["jc42:hwmon2:temp1"].Group != "memory" || readings["amdgpu:hwmon1:temp1"].Group != "gpu" || readings["coretemp:hwmon0:fan2"].Unit != "RPM" {
		t.Fatal("incorrect channel")
	}
}
