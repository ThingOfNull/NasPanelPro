# NasPanel Pro 运行与运维说明

## Docker Compose 部署（推荐）

```bash
mkdir -p ./configs
cp configs/nodes.example.json ./configs/nodes.json
# 按需编辑 ./configs/nodes.json（切勿提交含 API Key 的配置文件到 Git）
docker compose up -d --build
```

## 物理屏幕与 DRM/KMS

- 容器需要 `privileged: true` 与 `/dev/dri:/dev/dri` 设备映射，以便接管 DRM Master（覆盖内核 `fbcon` 终端）并通过双缓冲 Dumb Buffer 直接输出到 HDMI/DP/DSI 小屏。
- 若物理面板原生为竖屏（如 `480×1280`），而逻辑画布为横屏（`1280×480`），默认开启 `auto_rotate` 自动旋转 90°。若实际安装方向相反，可在 WebUI「屏幕监控」页一键热切换 `90° / 270° / 0° / 180°`，无需重启容器。
- 若宿主机无物理屏幕或仅作预览，可设置 `NASPANEL_DRM_DISABLE=1`。

## 环境变量

| 变量 | 默认值 | 说明 |
|---|---|---|
| `NASPANEL_HTTP_ADDR` | `:8090` | WebUI 与 REST/SSE 服务监听地址 |
| `NASPANEL_LAYOUT_PATH` | `/app/configs/layout.json` | 布局配置文件路径 |
| `NASPANEL_NODES_PATH` | `/app/configs/nodes.json` | Netdata 节点配置文件路径 |
| `NASPANEL_DRM_DEVICE` | 自动探测 | 指定 DRM 设备，如 `/dev/dri/card0` |
| `NASPANEL_DRM_CONNECTOR` | 自动探测 | 指定连接器，如 `HDMI-A-1` |
| `NASPANEL_DRM_DISABLE` | `0` | 设为 `1` 关闭物理输出（虚拟模式） |
| `NASPANEL_ROTATE` | 由布局决定 | 强制覆盖屏幕旋转角（`0/90/180/270`） |
| `NASPANEL_CHROMIUM_BIN` | 自动探测 | Chromium 可执行文件路径 |
| `NASPANEL_REFRESH_MS` | `1000` | 默认刷新周期（毫秒） |
| `TZ` | `Asia/Shanghai` | 时钟与夜间模式时区 |
