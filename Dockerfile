# 构建阶段
FROM golang:1.26-alpine AS builder
# FROM harbor.ks.x/eclipse-che/golang:1.26-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制 go mod 文件
# COPY go.mod go.sum ./

# # 下载依赖
# RUN go mod download
ENV GOPROXY=https://goproxy.cn,direct

# 复制源代码
COPY . .

# 构建应用
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o main .

# 运行阶段
FROM alpine:3.20
# FROM harbor.ks.x/eclipse-che/alpine:3.20

# 安装 ca-certificates 以支持 HTTPS 请求
# RUN apk --no-cache add ca-certificates

# 创建非 root 用户
RUN adduser -D -s /bin/sh appuser

# 创建数据目录
RUN mkdir -p /app/data
RUN chown appuser:appuser /app/data

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/main .

# 更改文件所有权
RUN chown appuser:appuser main

# 切换到非 root 用户
USER appuser


# 暴露端口 (根据您的应用实际端口调整)
EXPOSE 8080

# 启动命令
CMD ["./main"]