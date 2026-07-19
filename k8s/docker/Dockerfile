# ============================================================
# 通用 Dockerfile — 多服务共用，通过 ARG 指定目标
#
# 构建示例:
#   docker build -f k8s/docker/Dockerfile --build-arg SVC=user   -t shop-user:latest   .
#   docker build -f k8s/docker/Dockerfile --build-arg SVC=goods  -t shop-goods:latest  .
#   docker build -f k8s/docker/Dockerfile --build-arg SVC=order  -t shop-order:latest  .
# ============================================================

# -------------------- 构建阶段 --------------------
FROM golang:1.26-alpine AS builder

ARG SVC
ENV GO111MODULE=on GOPROXY=https://goproxy.cn,direct

RUN apk add --no-cache git make protobuf-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 生成 wire 依赖注入代码
RUN go generate ./cmd/$SVC/...

# 编译
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/bin/$SVC ./cmd/$SVC/

# -------------------- 运行阶段 --------------------
FROM alpine:3.20

ARG SVC
RUN apk add --no-cache ca-certificates tzdata && \
    cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime && \
    echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app
COPY --from=builder /app/bin/$SVC .
COPY --from=builder /app/configs ./configs

EXPOSE 8000 9000
CMD ["sh", "-c", "./${SVC:-user} -conf ./configs/${SVC:-user}.yaml"]
