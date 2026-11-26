# 第一阶段：构建应用
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /app/soybean-backend ./cmd/server

# 第二阶段：运行应用
FROM alpine:latest

RUN apk add --no-cache ca-certificates bash

WORKDIR /app
COPY --from=builder /app/soybean-backend /app/
COPY config/settings.docker.yml /app/config/settings.yml
COPY docker-entrypoint.sh /app/
RUN chmod +x /app/docker-entrypoint.sh

EXPOSE 8080
ENTRYPOINT ["/app/docker-entrypoint.sh"]
