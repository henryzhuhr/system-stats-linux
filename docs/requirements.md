# system-stats-linux 需求文档

目标版本 v0.1.0 · 草案 · 2026-12-12

## 1. 使用场景与边界

在 Linux 宿主机上运行一个 Go 常驻服务。用户通过已有 SSH 隧道查看主机当前状态和最近一小时的变化，判断远程操作变慢是否伴随 CPU 饱和、内存紧张、磁盘 I/O 等待或网络异常。断开 SSH 后服务继续采样。

参考 [Stats 的监控模块](https://github.com/exelban/stats#features)，首版只支持 Linux 单机、只读查询。交付物为后端 Docker 镜像、前端 Nginx 镜像、compose.yaml 和部署说明。首版包含独立部署的只读 Web 仪表盘，后端只提供 API，不包含远程控制、资源阈值告警、跨主机汇总或持久化存储。以下默认值为设计建议，目标机硬件支持情况待实测。

## 2. 指标范围

P0 为首版必需能力。P1 按硬件和驱动支持情况扩展。所有百分比取值 0–100，容量用字节，速率用每秒增量。每项设备数据保留设备标识，避免聚合时重复计算。

| 优先级 | 模块 | 输出及口径 | Linux 数据来源建议 |
| --- | --- | --- | --- |
| P0 | 主机 | 主机名、发行版、内核、架构、在线秒数、逻辑 CPU 数、1/5/15 分钟平均负载 | /etc/os-release、uname、/proc/uptime、/proc/loadavg |
| P0 | CPU | 总体及各逻辑核使用率，单列 user、system、iowait、steal 占比 | /proc/stat |
| P0 | 内存 | 总量、可用量、已用量、使用率、缓存，Swap 总量和已用量 | /proc/meminfo |
| P0 | 文件系统 | 按挂载点显示类型、总量、已用量、普通用户可用量、使用率和 inode 使用率 | /proc/self/mountinfo、statfs |
| P0 | 块设备 | 每块物理盘的读写字节速率、读写 IOPS 和忙碌时间占比 | /proc/diskstats、/sys/block |
| P0 | 网络 | 各非回环接口的状态、收发累计字节、收发速率、错误和丢包计数 | /proc/net/dev、/sys/class/net |
| P1 | 散热 | 统一展示 CPU 封装及可用核心、GPU、内存、磁盘和其他热区温度（°C），以及风扇转速（RPM）。只读，按通道查询趋势，缺少读数时不推算 | /sys/class/hwmon、/sys/class/thermal |
| P1 | 供电 | 外接电源状态、电池电量、充放电状态、功率（W）、满充容量与设计容量之比 | /sys/class/power_supply |
| P1 | GPU | 驱动可提供时展示利用率、显存占用和温度 | DRM sysfs 或厂商接口 |
| P1 | 进程 | 分别按 CPU 和常驻内存列出前 5 个进程，仅返回 PID、进程名和指标值 | /proc/[pid] |

### 计算规则

- CPU 总时间为 user、nice、system、idle、iowait、irq、softirq、steal 之和，避免重复计入 guest。使用率为 100 × (1 − Δ(idle + iowait) / Δ总时间)。总体使用内核汇总行。
- 内存已用量为 MemTotal − MemAvailable，使用率以总量为分母。未配置 Swap 时总量和已用量为 0，使用率为 null。
- 文件系统已用量为总量减全部空闲量，使用率为已用量除以已用量与普通用户可用量之和再乘 100。默认排除虚拟、临时和远程文件系统。块设备默认排除分区和逻辑映射层。
- 速率按相邻有效计数差除以单调时钟实测间隔。首样本、计数回退、设备重新出现或分母为零时返回 null，下一次有效采样恢复。接口与磁盘热插拔无需重启。

## 3. 采样和查询

默认每 5 秒采样，保留最近 1 小时的 720 个快照，按时间淘汰并限制数量。重启清空历史。采样间隔、保留时长、监听端口、模块开关和设备过滤规则可配置。启动时校验配置，非法值报错退出。

后端只提供数据接口和健康检查，不提供页面或静态资源。前端位于 front/，使用 Vue 3 + TypeScript + Vite 构建；生产静态资源由 Nginx 容器托管，页面路由回退到 index.html，并通过同源 /api/ 反向代理访问后端。数据接口只提供 GET，统一返回 JSON。时间使用 UTC RFC 3339。请求读取缓存，不触发额外采样。

| 路径 | 行为 |
| --- | --- |
| /healthz | 最新快照未超过两个采样周期且启用的核心模块均正常返回 200，否则返回 503，列出异常模块。可选模块异常不影响健康状态 |
| /api/v1/stats | 返回最新快照，含 sampled_at、interval_seconds、各模块数据和状态。首次采样前返回 503 |
| /api/v1/history?module=cpu&from=…&to=… | 按时间升序返回指定模块在左闭右开区间内的样本，省略时间则返回保留期内全部样本。无数据返回空数组，未知模块或无效时间范围返回 400 |

每个模块记录采样时间及状态 ok、unsupported、denied、timeout 或 error。单模块失败时保留其余结果，失败数据返回 null，并给出简短原因。首轮速率等待基线属于正常状态。采集超时不得阻塞其他模块或产生无限积压。最新快照超过两个周期时标记 stale，查询仍可查看采样时间和已有数据。

## 4. 部署与运行

- 首版发布 Linux amd64 后端 Docker 镜像和前端 Nginx 镜像。后端使用多阶段构建，运行层只包含静态 Go 程序，以非特权用户运行；前端使用 Node 多阶段构建 Vue 3 + TypeScript + Vite 页面，运行层由非特权 Nginx 托管生成的静态资源。后端日志输出到 stdout/stderr，收到 SIGTERM 时优雅退出。Docker Compose 使用 unless-stopped 重启策略。
- 默认后端仅监听 127.0.0.1:9110，前端 Nginx 监听 127.0.0.1:8080，首版通过 SSH 转发访问前端，不提供公网入口。服务无需保存 SSH 凭据，不采集进程命令行或环境变量。
- 目标机验收时按默认配置运行 24 小时，平均 CPU 开销低于单个逻辑核的 1%，峰值 RSS 低于 64 MiB。记录实际设备数量与测量结果，作为后续优化基线。

### Docker Compose 部署

以下为完整首版目标。开发版启动步骤见 [README](../README.md)。

统一启动步骤见 [README](../README.md)。如需独立部署，后端和前端分别构建镜像并按版本打标签。独立部署时在仓库根目录的 .env 中设置 STATS_IMAGE，在 front/.env 中设置 STATS_WEB_IMAGE，值为已发布的完整镜像名和版本标签。升级或回滚时修改对应标签并重新执行以下命令。

```sh
# 后端
docker compose config --quiet
docker compose pull
docker compose up -d
docker compose logs --tail=50 stats
curl http://127.0.0.1:9110/healthz

# 前端
docker compose -f front/compose.yaml config --quiet
docker compose -f front/compose.yaml pull
docker compose -f front/compose.yaml up -d
docker compose -f front/compose.yaml logs --tail=50 web
```

后端容器使用 Linux 主机网络以采集真实网卡数据，服务必须遵守 STATS_LISTEN 的回环绑定。以 STATS_HOST_ROOT 为前缀读取宿主机的 proc、sys、etc 和挂载点。挂载表例外，直接解析容器内的 /proc/self/mountinfo 时只统计 /host 及其下属挂载，输出时移除前缀。主机名从宿主机配置读取。缺少挂载时明确报错，禁止静默返回容器自身指标。

前端容器同样使用主机网络，Nginx 监听 127.0.0.1:8080 并把 /api/ 反向代理到 127.0.0.1:9110，浏览器只访问前端入口。前后端容器必须在同一台宿主机上运行；前端不读取宿主机文件，也不需要挂载。

此方案会让后端容器读取宿主机上普通用户可访问的文件。仅部署可信镜像，要求宿主机支持递归只读挂载，验收时核对所有子挂载均为只读，禁止特权模式和 Docker API 访问。用宿主机的 df 和 ip 对照容器返回的挂载点和网卡，重建容器后重新验证。

部署后可在客户端建立转发到前端入口，再从另一终端访问页面和代理后的 API。

```sh
ssh -N -L 19110:127.0.0.1:8080 user@server.example.com
```

```sh
curl http://127.0.0.1:19110/api/v1/stats
```

浏览器打开 http://127.0.0.1:19110/ 即可查看仪表盘。

## 5. 首版验收

1. 在目标机启动服务，两个采样周期内可查询全部 P0 模块。断开 SSH 再连接，历史采样连续。
2. 使用固定的 procfs 样本验证 CPU、内存、磁盘和网络公式。实机对照 free、df、ip -s link 和同时间窗口的 mpstat，记录口径和采样时间差。
3. 模拟计数回退、网卡移除、权限不足及单模块超时，确认无负速率或虚假零值，其他模块仍更新，健康状态按约定变化。
4. 模拟超过一小时的采样，确认旧数据淘汰、查询边界正确、重启后历史清空。并发读取期间通过 Go 竞态检测。
5. 验证监听地址仅为回环地址，普通用户可运行，完成 24 小时资源测量。另行记录目标机可读取的传感器和供电字段，供 P1 排期。
6. 前后端分别启动后，通过前端 Nginx 访问页面和 /api/ 代理；确认 Go 服务不再提供页面或静态资源，/healthz 代理后端响应，后端不可达时不能回退到首页。

## 6. Go 实现方案

采用 Go，采集器直接读取 procfs 和 sysfs，HTTP 服务使用 Gin（底层为标准库 net/http），日志通过标准库 log/slog 接入 zap 后端。系统读取和速率计算集中在 pkg/sysinfo，只依赖标准库；internal/service 负责采样调度、超时、状态和历史。Go 服务只提供 API 和健康检查；前端 Vue 3 + TypeScript + Vite 源码位于 front/，构建后由独立的 Nginx 容器托管。定时采样与请求处理独立运行，采集完成后发布只读快照，使用固定容量的环形缓冲区保存历史。默认以 CGO_ENABLED=0 构建 Linux amd64 版本。

首版按第 4 节验收。通过验收后，再评估将采样间隔缩短到 2 秒的成本。保持一小时历史需要将容量从 720 增至 1800 个快照。优化实验以无查询时平均 CPU 低于单核 0.1%、正常查询负载下低于单核 0.5%、常驻内存低于 20 MiB、二进制小于 15 MiB 为目标，测试时记录查询频率和持续时间。

### 技术参考

参考 [EndPoll 的 Go 服务入口](https://github.com/exelban/endpoll/blob/master/main.go) 和 [部署示例](https://github.com/exelban/endpoll#installation)，将采样调度、历史存储和 HTTP 查询分开，便于独立测试。首版仍使用内存环形缓冲区。若后续需要跨重启保留历史，再评估 BoltDB、SQLite 和按时间聚合的存储成本。配置热更新留待后续评估。
