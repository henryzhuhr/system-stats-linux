package service

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func filesystems(root string, skip map[string]bool) (any, error) {
	data, e := os.ReadFile("/proc/self/mountinfo")
	if e != nil {
		return nil, e
	}
	out := map[string]any{}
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
		if e := syscall.Statfs(path, &s); e != nil {
			if mount == "/" {
				return nil, e
			}
			if os.IsPermission(e) {
				out[mount] = map[string]string{"status": "denied", "type": t[0]}
				continue
			}
			if os.IsNotExist(e) {
				continue
			}
			return nil, e
		}
		readable++
		b := uint64(s.Bsize)
		used := s.Blocks - s.Bfree
		out[mount] = map[string]any{"type": t[0], "total_bytes": s.Blocks * b, "used_bytes": used * b, "available_bytes": s.Bavail * b, "usage_percent": percent(used, used+s.Bavail), "inode_usage_percent": percent(s.Files-s.Ffree, s.Files)}
	}
	if readable == 0 {
		return nil, errInvalid
	}
	return out, nil
}
