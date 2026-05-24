FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git

# 复制所有文件
COPY . .

# 下载依赖并生成go.sum
RUN go mod download && go mod tidy

# 编译
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/main.go

# 运行阶段
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从builder阶段复制编译好的二进制文件
COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]
