package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("STATS_LISTEN", "127.0.0.1:9110")
	t.Setenv("STATS_INTERVAL", "3s")
	t.Setenv("STATS_HOST_ROOT", "/host")
	c, err := Load([]string{"-interval=2s"})
	if err != nil || c.Interval != 2*time.Second || c.Root != "/host" {
		t.Fatal(c, err)
	}
	for _, arg := range []string{"-listen=0.0.0.0:9110", "-interval=0s", "-host-root=relative"} {
		if _, err := Load([]string{arg}); err == nil {
			t.Fatal(arg)
		}
	}
}
