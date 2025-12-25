# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git ca-certificates

# 复制go.mod和go.sum
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 编译
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o opcua-server cmd/main.go

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从builder阶段复制二进制文件
COPY --from=builder /app/opcua-server .

# 创建logs目录
RUN mkdir -p logs

# 暴露端口
EXPOSE 4840 50001

# 设置环境变量
ENV OPCUA_ENDPOINT="opc.tcp://0.0.0.0:4840"
ENV DATA_PORT="0.0.0.0:50001"

CMD ["./opcua-server"]
