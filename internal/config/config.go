package config

import (
	"errors"
	"flag"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Listen, Root        string
	Interval, Retention time.Duration
	Modules, Exclude    []string
}

func Load(args []string) (Config, error) {
	var c Config
	f := flag.NewFlagSet("stats", flag.ContinueOnError)
	f.SetOutput(os.Stderr)
	f.StringVar(&c.Listen, "listen", env("STATS_LISTEN", "127.0.0.1:9110"), "loopback address:port")
	f.StringVar(&c.Root, "host-root", env("STATS_HOST_ROOT", "/"), "absolute host root")
	interval := f.String("interval", env("STATS_INTERVAL", "5s"), "sample interval")
	retention := f.String("retention", env("STATS_RETENTION", "1h"), "history window")
	modules := f.String("modules", env("STATS_MODULES", "host,cpu,gpu,memory,filesystem,disk,sensors,network,battery,bluetooth"), "enabled modules")
	exclude := f.String("exclude", env("STATS_EXCLUDE", ""), "excluded devices and mounts")
	if err := f.Parse(args); err != nil {
		return c, err
	}
	addr, err := netip.ParseAddrPort(c.Listen)
	if err != nil || !addr.Addr().IsLoopback() || addr.Port() == 0 {
		return c, errors.New("expected loopback IP and nonzero port")
	}
	c.Interval, err = time.ParseDuration(*interval)
	if err != nil || c.Interval < time.Second || c.Interval > time.Hour {
		return c, errors.New("interval must be between 1s and 1h")
	}
	if f.NArg() != 0 || !filepath.IsAbs(c.Root) {
		return c, errors.New("expected absolute host root and no positional arguments")
	}
	c.Retention, err = time.ParseDuration(*retention)
	if err != nil || c.Retention < c.Interval || c.Retention > 10000*c.Interval {
		return c, errors.New("retention must cover 1 to 10000 samples")
	}
	c.Modules = strings.Split(*modules, ",")
	c.Exclude = strings.Split(*exclude, ",")
	return c, nil
}
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
