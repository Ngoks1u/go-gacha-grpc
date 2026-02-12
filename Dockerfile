# ====================================
# 第一阶段：编译 (Builder)
# ====================================
FROM golang:1.24-alpine AS builder

# 设置 Go 代理 (让下载依赖飞快)
ENV GOPROXY=https://goproxy.cn,direct

WORKDIR /app

# 1. 先下载依赖 (利用 Docker 缓存层)
COPY go.mod go.sum ./
RUN go mod download

# 2. 复制代码并编译
COPY . .
# 编译 main.go，生成名为 server 的二进制文件
RUN go build -o server cmd/main.go

# ====================================
# 第二阶段：运行 (Runner)
# ====================================
FROM alpine:latest

# 1. 安装基础工具 (时区设置)
# 之前的教训：必须安装 tzdata，否则时间是 UTC
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk add --no-cache tzdata

# 设置时区为上海
ENV TZ=Asia/Shanghai

WORKDIR /app

# 2. 从第一阶段把编译好的“server”文件拷过来
COPY --from=builder /app/server .

# 3. ⚠️ 极其重要：把配置文件也拷过来！
# 否则程序启动找不到 config/config.yaml 会直接 panic
COPY --from=builder /app/config ./config

# 暴露端口 (跟 config.yaml 里的一致)
EXPOSE 8088

# 启动！
CMD ["./server"]