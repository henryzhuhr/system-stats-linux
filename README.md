# system-stats-linux

面向 Linux 宿主机的 Go 监控服务，计划通过 Docker Compose 部署，提供只读 HTTP 接口查询资源使用情况和最近一小时的采样历史。

当前处于设计阶段，首个目标版本为 v0.1.0。尚无可运行的服务或镜像。

- [指标与部署需求](docs/requirements.md)
- [分支与版本规范](docs/versioning.md)
- [变更记录](CHANGELOG.md)

## 致谢

感谢 [Serhiy Mytrovtsiy 和 Stats 的贡献者](https://github.com/exelban/stats) 将这款 macOS 系统监控工具开源。Stats 对 CPU、内存、磁盘、网络和硬件传感器的指标划分，为我们设计 Linux 服务器监控服务提供了参考。

本项目独立开发，目前仅参考了 Stats 的功能设计，未引入其源代码或资源。

## 开源许可

本项目与 [Stats](https://github.com/exelban/stats/blob/master/LICENSE) 均采用 [MIT 许可证](LICENSE)。分发本项目的副本或实质性部分时，请保留版权声明和许可声明。
