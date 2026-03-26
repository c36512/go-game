# ---------- build stage ----------
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

# 加速 & 规避 CGO 问题
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

# 先拷贝 go.mod / go.sum，利用缓存
COPY go.mod go.sum common ./
RUN go mod download

# 再拷贝源码
COPY . .

# 编译
RUN go build -o app gateway/main.go

# ---------- runtime stage ----------
FROM alpine:3.19

WORKDIR /app

# 证书 & 时区（Web / HTTPS 常用）
RUN apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime

COPY --from=builder /app/app .
#COPY --from=builder /app/gateway/config.yaml .

EXPOSE 8666
EXPOSE 6060

ENTRYPOINT ["./app", "-c", "config.yaml"]

