//go:build !linux

package service

import "errors"

func filesystems(string, map[string]bool) (any, error) { return nil, errors.ErrUnsupported }
