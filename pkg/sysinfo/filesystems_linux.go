package sysinfo

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func filesystems(root string, skip map[string]bool) (map[string]Filesystem, error) {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil, err
	}
	out := map[string]Filesystem{}
	readable := 0
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	for line := range strings.Lines(string(data)) {
		left, right, ok := strings.Cut(line, " - ")
		f, t := strings.Fields(left), strings.Fields(right)
		if !ok || len(f) < 5 || len(t) < 2 {
			continue
		}
		path := unescape.Replace(f[4])
		rel, err := filepath.Rel(root, path)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		mount := filepath.Join("/", rel)
		if skip[mount] || (!strings.HasPrefix(t[1], "/dev/") && t[0] != "zfs" && !(mount == "/" && t[0] == "overlay")) {
			continue
		}
		var s syscall.Statfs_t
		if err := syscall.Statfs(path, &s); err != nil {
			if mount == "/" {
				return nil, err
			}
			if os.IsPermission(err) {
				out[mount] = Filesystem{Type: t[0], Status: "denied"}
				continue
			}
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		readable++
		b := uint64(s.Bsize)
		used := s.Blocks - s.Bfree
		out[mount] = Filesystem{
			Type:              t[0],
			TotalBytes:        s.Blocks * b,
			UsedBytes:         used * b,
			AvailableBytes:    s.Bavail * b,
			UsagePercent:      percent(used, used+s.Bavail),
			InodeUsagePercent: percent(s.Files-s.Ffree, s.Files),
		}
	}
	if readable == 0 {
		return nil, errInvalid
	}
	return out, nil
}
