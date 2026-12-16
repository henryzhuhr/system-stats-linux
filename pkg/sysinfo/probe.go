package sysinfo

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Options 控制系统信息的读取来源和过滤规则。
type Options struct {
	// Root 是宿主机文件系统根目录；为空时使用 /。
	Root string
	// Exclude 中的名称会从网络接口、块设备和文件系统挂载点中排除。
	Exclude []string
}

// Probe 保存系统的速率基线，同一实例用于连续的指标采集。
// Probe 的方法可以并发调用，CPU、磁盘和网络的速率状态分别串行更新。
type Probe struct {
	root string
	skip map[string]bool

	cpuRate     rateState
	diskRate    rateState
	networkRate rateState
}

type rateState struct {
	mu   sync.Mutex
	prev counters
	at   time.Time
}

// New 创建 Probe。Root 为空时使用 /，Exclude 会被复制。
func New(opts Options) *Probe {
	root := opts.Root
	if root == "" {
		root = "/"
	}
	skip := make(map[string]bool, len(opts.Exclude))
	for _, name := range opts.Exclude {
		skip[name] = true
	}
	return &Probe{root: root, skip: skip}
}

// errInvalid 表示系统数据缺失或格式无效。
var errInvalid = errors.New("invalid host metrics")

func (p *Probe) read(path string) (string, error) {
	b, err := os.ReadFile(filepath.Join(p.root, path)) // #nosec G304 -- 路径由调用方提供的宿主机根目录和固定文件名拼接。
	return string(b), err
}
