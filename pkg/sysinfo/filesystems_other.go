//go:build !linux

package sysinfo

import "errors"

func filesystems(string, map[string]bool) (map[string]Filesystem, error) {
	return nil, errors.ErrUnsupported
}
