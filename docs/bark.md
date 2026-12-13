# Bark 通知

在 [Bark](https://github.com/Finb/Bark) 客户端取得设备密钥。在 compose.yaml 同目录创建权限为 600 的本地 .env 文件，保留已有的 STATS_IMAGE 设置，补充以下配置。请勿提交文件或分享展开后的 Compose 配置。

```dotenv
STATS_BARK_ENABLED=true
STATS_BARK_DEVICE_KEY=替换为设备密钥
STATS_BARK_SERVER=https://api.day.app
```

执行 `docker compose up -d` 重建容器。首次采样正常时收到启动通知，否则收到异常模块列表。失败模块集合变化时通知一次，全部恢复后发送恢复通知。关闭时将开关改为 false 并重新创建容器。

适配器使用 [bark-server API V2](https://github.com/Finb/bark-server/blob/master/docs/API_V2.md)，自动在服务地址后追加 /push。自建服务请填写 HTTPS 基础地址，不含设备密钥、查询参数或 /push。仅回环 IP 允许 HTTP。

默认关闭。启用后服务端会收到设备密钥、固定标题、分组和采集状态，不发送主机名和具体指标。使用 HTTPS 传输，未启用 Bark 消息端到端加密。容器管理者可读取环境变量。发送超时 10 秒，内存队列最多暂存 16 条，发送失败不重试，重启不补发。此功能不检测整机失联或资源使用率超限。
