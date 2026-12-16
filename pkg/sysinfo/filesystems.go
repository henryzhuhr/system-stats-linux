package sysinfo

import "context"

// Filesystem 描述一个挂载点的类型和容量指标。
// Status 非空表示该挂载点不可读，此时其余指标无效。
type Filesystem struct {
	Type              string
	Status            string
	TotalBytes        uint64
	UsedBytes         uint64
	AvailableBytes    uint64
	UsagePercent      *float64
	InodeUsagePercent *float64
}

// Filesystems 返回宿主机根目录范围内的可读挂载点及其容量指标。
func (p *Probe) Filesystems(ctx context.Context) (map[string]Filesystem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return filesystems(p.root, p.skip)
}
