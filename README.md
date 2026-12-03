# NasPanel Pro

**English** | [中文](#naspanel-pro-中文)

A **modern, true 100% WYSIWYG**, X11/Wayland-less **direct Linux DRM/KMS hardware telemetry panel** for home NAS / TrueNAS / homelab secondary displays (such as 8.8" / 7.9" `480×1280` / `1280×480` bar LCD screens).

![NasPanel Pro live DRM display output](docs/screenshot.png)

*Live output captured directly from `/dev/dri/card0` hardware framebuffer (`480×1280@60Hz` rotated `90°` to `1280×480`).*

---

## Architecture Highlights

- **100% Pixel-Perfect WYSIWYG**: One unified React + SVG telemetry engine (`<PanelCanvas />`) renders identically in the **Web Studio Editor**, the **Live Preview (`/display`)**, and on the **Physical HDMI/DRM Screen** via an embedded headless Chromium CDP bridge.
- **Pure-Go Direct DRM/KMS Presenter (Zero CGO, Zero Raylib, Zero X11/Wayland)**:
  - Talks directly to Linux `/dev/dri/card0` using double-buffered `XRGB8888` dumb buffers with proper hardware stride/pitch handling (`amdgpu`, `i915`, `vc4`, `simpledrm`, etc.) and `/dev/fb0` fallback.
  - **Instant Hot Rotation** (`0° / 90° / 180° / 270° / Auto`) and **Brightness / Scheduled Night Dimming** with zero restart.
  - **60 FPS Hardware-Vsynced Cross-Fade** transitions between scenes.
  - **Live Framebuffer Mirror** (`/api/display/screenshot`) directly in the WebUI.
- **Unified Netdata Telemetry & Expression Engine**:
  - Chronological (`options=flip`), null-safe aligned time-series parsing + backward non-null scan for slow hardware sensors (`drivetemp`, `lm-sensors`).
  - Automatic Netdata dimension `id ↔ name` resolution (fixes `InOctets`/`received`, `in`/`reads`, `size`/`arcsz`, etc.).
  - Automatic unit formatting driven by Netdata's native `units` metadata (`%`, `MiB`/`GiB`, `KiB/s`, `Mbps`/`Gbps`, `°C`, `W`, `RPM`, `MHz`, uptime duration) + `abs_values` support for signed TX/write metrics.
  - Composite dimension expressions (`expr-lang`) with math helpers (`abs`, `min`, `max`, `round`, `floor`, `ceil`, `clamp`, `sqrt`) and multi-line `"Label: expr"` support.
- **Modern Studio WebUI**:
  - Visual drag-and-drop & 8-edge resize editor with Undo/Redo, keyboard shortcuts, smart chart auto-binding, live Go-evaluated draft previews, 5 curated dark telemetry themes, and 1-click presets.
  - Bilingual UI (**中文 / English**).

---

## Docker Deployment (Recommended)

1. Prepare your config directory (keep secrets/API keys outside git):

```bash
mkdir -p ./configs
cp configs/nodes.example.json ./configs/nodes.json
# Edit ./configs/nodes.json to point to your Netdata endpoint(s)
```

2. Review `docker-compose.yml` (adjust macvlan network / static IP or switch to `ports: ["8090:8090"]`) and start:

```bash
docker compose up -d --build
```

3. Open **`http://<container-ip>:8090/`** in your browser to customize scenes, rotate the screen, or adjust brightness.

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `NASPANEL_HTTP_ADDR` | `:8090` | HTTP listen address for WebUI, API & SSE stream |
| `NASPANEL_LAYOUT_PATH` | `configs/layout.json` | Layout configuration JSON file |
| `NASPANEL_NODES_PATH` | `configs/nodes.json` | Netdata data source nodes JSON file |
| `NASPANEL_DRM_DEVICE` | auto (`/dev/dri/card0`) | Override DRM card device path |
| `NASPANEL_DRM_CONNECTOR` | auto (first connected) | Override connector name (e.g. `HDMI-A-1`) |
| `NASPANEL_DRM_DISABLE` | `0` | Set `1` to run in virtual preview mode without DRM |
| `NASPANEL_ROTATE` | *(from layout)* | Hard-override rotation (`0`, `90`, `180`, `270`) |
| `NASPANEL_CHROMIUM_BIN` | auto | Path to Chromium binary |
| `NASPANEL_REFRESH_MS` | `1000` | Default telemetry & capture refresh period (ms) |
| `TZ` | `Asia/Shanghai` | Timezone for clock widget & night mode schedule |

---

# NasPanel Pro (中文)

[English](#naspanel-pro) | **中文**

面向 **家庭 NAS / TrueNAS / Homelab** 副屏（如 8.8 寸 / 7.9 寸 `480×1280` / `1280×480` 长条副屏）打造的 **现代化、100% 所见即所得** 无桌面直连 **Linux DRM/KMS** 性能监控面板。

## 核心特性

- **真正 100% 所见即所得（WYSIWYG）**：Web 编排画布、`/display` 预览页与物理 HDMI/DRM 屏幕共享同一套 React + SVG 渲染引擎（`<PanelCanvas />`），由内置 Headless Chromium CDP 渲染并直出物理帧缓冲，字体、间距、图表、配色完全像素级一致。
- **纯 Go 直连 DRM/KMS 渲染输出（零 CGO / 零 Raylib / 零 X11/Wayland）**：
  - 直接操作 `/dev/dri/card0` 双缓冲 `XRGB8888` Dumb Buffer（完整适配 `amdgpu`/`i915`/`vc4` 等硬件行对齐 pitch），并支持 `/dev/fb0` 自动回退。
  - **热生效旋转（0° / 90° / 180° / 270° / Auto）** 与 **亮度调节 / 夜间定时调暗**，无需重启容器。
  - **60 FPS 硬件垂直同步渐变切屏**，支持 WebUI 实时查看物理屏幕帧缓冲镜像。
- **统一 Netdata 采集与公式引擎**：
  - 统一 `options=flip` 时序拉取 + 慢速传感器（如硬盘温度 `drivetemp`）回溯取最新有效值 + `id ↔ name` 维度自动映射。
  - 自动识别 Netdata 原生单位（`%`、`MiB`/`GiB`、`KiB/s`、`Mbps`/`Gbps`、`°C`、`W`、`RPM`、`MHz`、运行时长），支持负值取绝对值（修正上传/写入负号）。
  - 支持多维度曲线、柱状图与复合公式（内置 `abs` / `min` / `max` / `round` / `clamp` 等函数及 `标签: 公式` 语法）。
- **现代化 Studio WebUI**：拖拽与 8 边缩放、撤销/重做、快捷键、指标自动绑定维度、5 套高对比暗黑主题、一键模板、双语切换。

## 快速部署（Docker Compose）

1. 在宿主机挂载目录准备配置（注意：`configs/nodes.json` 与 `configs/layout.json` 已加入 `.gitignore`，不会提交至 Git）：
2. 按需修改 `docker-compose.yml` 中的 macvlan 网络名与 IP，运行：

```bash
docker compose up -d --build
```

3. 浏览器打开 **`http://<容器IP>:8090/`** 即可在线编排布局、实时预览并热调屏幕方向与亮度。

## 开源许可

MIT License
