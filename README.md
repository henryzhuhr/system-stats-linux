# system-stats-linux

面向 Linux 宿主机的 Go 监控服务，通过 Docker Compose 部署，提供只读 HTTP 接口查询资源使用情况和最近一小时的采样历史。

首个目标版本为 v0.1.0，当前[候选版本](VERSION)尚未发布。当前开发版默认每 5 秒采集主机信息、CPU、内存、文件系统、块设备和网络数据。内存中最多保存最近一小时的 720 个快照，重启后清空。

## 监控仪表盘

启动后在主机浏览器打开 [仪表盘](http://127.0.0.1:9110/)。远程访问请先按[部署说明](docs/requirements.md#docker-compose-部署)建立 SSH 转发，再打开 [本地转发地址](http://127.0.0.1:19110/)。页面会展示主机名和设备信息，请勿直接开放到公网。

按 [Stats 的模块顺序](https://github.com/exelban/stats/blob/master/Stats/AppDelegate.swift) 排列 CPU、GPU、内存、磁盘、传感器、网络和电池卡片，下方依次为蓝牙、时钟、远程。蓝牙仅展示适配器运行状态，时钟显示浏览器当地时间和 UTC，远程展示当前连接和各模块状态。

点击「传感器」按 CPU、GPU、内存、磁盘、其他热区和风扇分组查看。选择通道可查看当前、平均、峰值和历史曲线。首页优先展示首个有效 CPU 温度通道。驱动未暴露的通道显示未提供，风扇停转的有效读数为 0 RPM。温度按驱动标签归类，可能存在无法识别的热区。显卡负载依赖驱动提供 gpu_busy_percent。

点击指标卡片打开详情。点击逻辑核心或通过下拉菜单筛选单个核心、磁盘或网卡，趋势图随选择更新。使用顶部导航切换模块，点击「← 总览」或使用浏览器后退返回。可切换最近 5 分钟、15 分钟和 1 小时，历史不足时按已有样本绘制。磁盘和网络显示各设备有效速率之和，虚拟网卡可能重复统计流量。右上角可立即刷新或选择自动刷新间隔（默认 5 秒，最低 1 秒）。选择「关闭」后仅在进入页面或手动刷新时加载。设置保存在当前浏览器，总览和详情页共用。刷新不会改变服务器采样频率。如需每秒产生新样本，在 Compose 的 .env 中设置 `STATS_INTERVAL=1s` 并重新运行 `docker compose up -d`。HTML、CSS 与 JavaScript 随 Go 二进制一起发布，无需安装 Node.js。

根路径 `/` 与 `/stats/` 均为总览。各模块为独立 Web 路由，可直接访问、收藏和在新标签页打开。

| 页面 | 路径 |
| --- | --- |
| CPU、GPU、内存 | `/stats/cpu/`、`/stats/gpu/`、`/stats/memory/` |
| 磁盘、传感器、网络 | `/stats/disk/`、`/stats/sensors/`、`/stats/network/` |
| 电池、蓝牙、时钟、远程 | `/stats/battery/`、`/stats/bluetooth/`、`/stats/clock/`、`/stats/remote/` |

例如 `/stats/cpu/?device=cpu2&minutes=5` 显示逻辑核心 CPU 2 最近 5 分钟的趋势。设备和时间范围写入当前页面地址，刷新后保留。分享地址前请检查其中的设备名称。

右上角的「配色」可切换单色和混色。单色统一所有指标的强调色，混色可分别调整 CPU、内存、磁盘读写、网络收发和文件系统。同色双曲线用虚线表示写入或上传。设置仅保存在当前浏览器，点击「恢复默认」回到初始混色。异常状态和高占用警示保留警示色。

## 在 Linux 上运行

```sh
export STATS_IMAGE=system-stats-linux:dev
docker build -t "$STATS_IMAGE" .
docker compose up -d
curl -fsS http://127.0.0.1:9110/healthz
curl -fsS http://127.0.0.1:9110/api/v1/stats
curl -fsS "http://127.0.0.1:9110/api/v1/history?module=cpu"
docker compose down
```

Compose 使用主机网络并将宿主机根目录只读挂载到 /host。请仅在可信环境运行，确保子挂载也为只读。容器可以读取普通用户有权访问的宿主机文件。默认遮蔽 Docker 数据目录 `/var/lib/docker`，如使用自定义目录，需同步调整 compose.yaml 中的 tmpfs 目标。挂载传播可能带入后续新增的可写子挂载，主机挂载变化后需重新检查并重建容器。Docker Desktop 等虚拟机环境反映 Linux 虚拟机的指标。

- /healthz 检查所有已启用模块，缺少快照、采样失败或快照超过两个采样周期时返回 503。部分子挂载不可读时单独标记 denied。
- /api/v1/stats 返回缓存。首次采样、计数器回退或设备重新出现时，速率为 null。模块失败时查看 modules 内的状态和采样时间。
- /api/v1/history 需要 module，可选 RFC3339 时间参数 from（含）和 to（不含）。按模块采样时间升序返回。未知模块或无效范围返回 400。

## 本地开发

使用 Go 1.26，在 Linux 上运行 `go run ./cmd/stats`。参数优先于环境变量。

| 参数 | 环境变量 | 默认值 |
| --- | --- | --- |
| -listen | STATS_LISTEN | 127.0.0.1:9110，仅限回环地址 |
| -host-root | STATS_HOST_ROOT | /，容器内为 /host |
| -modules | STATS_MODULES | host,cpu,gpu,memory,filesystem,disk,sensors,network,battery,bluetooth |
| -exclude | STATS_EXCLUDE | 逗号分隔设备名或挂载点，默认排除 lo |
| -retention | STATS_RETENTION | 1h，最多 10000 个采样周期 |
| -interval | STATS_INTERVAL | 5s，范围 1s 至 1h |

```sh
go test -race ./...
go vet ./...
golangci-lint run
```

- [指标与部署需求](docs/requirements.md)
- [Bark 通知配置（默认关闭）](docs/bark.md)
- [通知架构与渠道选型（提案）](docs/notifications.md)
- [分支与版本规范](docs/versioning.md)
- [变更记录](CHANGELOG.md)

## 致谢

感谢 [Serhiy Mytrovtsiy 和 Stats 的贡献者](https://github.com/exelban/stats) 将这款 macOS 系统监控工具开源。Stats 对 CPU、内存、磁盘、网络和硬件传感器的指标划分，为我们设计 Linux 服务器监控服务提供了参考。

也感谢 [EndPoll](https://github.com/exelban/endpoll) 的作者和贡献者。我们在设计 Go 服务时，参考了 EndPoll 如何组织采集任务、存储历史数据，以及通过 Docker Compose 部署服务。

本项目独立开发，目前未引入这两个项目的源代码或资源。

## 开源许可

本项目与 [Stats](https://github.com/exelban/stats/blob/master/LICENSE) 均采用 [MIT 许可证](LICENSE)。分发本项目的副本或实质性部分时，请保留版权声明和许可声明。
