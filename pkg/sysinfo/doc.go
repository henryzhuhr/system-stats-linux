// Package sysinfo 读取 Linux 主机的 procfs、sysfs 和挂载信息，提供只读的系统指标。
//
// 包内不依赖 HTTP、日志或应用配置。CPU、磁盘和网络读取在 Probe 中保存速率基线，
// 其余读取无状态；Probe 的方法可以并发调用。
package sysinfo
