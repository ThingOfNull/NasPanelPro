# syntax=docker/dockerfile:1

ARG DOCKER_MIRROR=""
ARG NPM_REGISTRY="https://registry.npmmirror.com"
ARG GOPROXY="https://goproxy.cn,direct"
ARG APT_MIRROR="mirrors.aliyun.com"

# Stage 1: Build React WebUI & shared PanelCanvas renderer
FROM ${DOCKER_MIRROR}node:22-alpine AS webui-builder
ARG NPM_REGISTRY
WORKDIR /src/webui
COPY webui/package.json webui/package-lock.json* ./
RUN npm config set registry "${NPM_REGISTRY}" && \
    (npm ci --no-audit --no-fund || npm install --no-audit --no-fund)
COPY webui/ ./
RUN npm run build

# Stage 2: Build pure-Go backend (zero CGO / zero Raylib / runs unit tests!)
FROM ${DOCKER_MIRROR}golang:1.23-alpine AS go-builder
ARG GOPROXY
WORKDIR /src
ENV GOPROXY="${GOPROXY}"
COPY go.mod go.sum* ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY --from=webui-builder /src/internal/server/webui-dist ./internal/server/webui-dist
RUN go mod tidy && \
    go test -v ./... && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/naspanel ./cmd/naspanel

# Stage 3: Minimal runtime with Headless Chromium + crisp CJK & Monospace fonts
FROM ${DOCKER_MIRROR}debian:bookworm-slim
ARG APT_MIRROR
ENV DEBIAN_FRONTEND=noninteractive \
    TZ=Asia/Shanghai \
    NASPANEL_HTTP_ADDR=:8090 \
    NASPANEL_LAYOUT_PATH=/app/configs/layout.json \
    NASPANEL_NODES_PATH=/app/configs/nodes.json \
    NASPANEL_CHROMIUM_BIN=/usr/bin/chromium

RUN if [ -n "${APT_MIRROR}" ] && [ -f /etc/apt/sources.list.d/debian.sources ]; then \
      sed -i "s|deb.debian.org|${APT_MIRROR}|g; s|security.debian.org|${APT_MIRROR}|g" /etc/apt/sources.list.d/debian.sources; \
    fi && \
    apt-get update && apt-get install -y --no-install-recommends \
      chromium \
      ca-certificates \
      tzdata \
      fontconfig \
      fonts-noto-cjk \
      fonts-jetbrains-mono \
      fonts-dejavu-core \
    && (apt-get install -y --no-install-recommends fonts-inter || true) \
    && fc-cache -f \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=go-builder /out/naspanel /app/naspanel
COPY --from=go-builder /src/go.sum /app/go.sum.built
RUN mkdir -p /app/configs

EXPOSE 8090
VOLUME ["/app/configs"]

ENTRYPOINT ["/app/naspanel"]
