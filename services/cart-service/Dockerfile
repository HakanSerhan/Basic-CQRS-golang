FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git ca-certificates tzdata
WORKDIR /app
COPY go.work go.work.sum* ./
COPY pkg/ ./pkg/
COPY services/cart-service/ ./services/cart-service/
WORKDIR /app/services/cart-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/cart-service ./cmd/main.go

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata && addgroup -g 1000 appgroup && adduser -u 1000 -G appgroup -D appuser
WORKDIR /app
COPY --from=builder /app/bin/cart-service .
USER appuser
EXPOSE 8084
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 CMD wget --no-verbose --tries=1 --spider http://localhost:8084/health || exit 1
ENTRYPOINT ["./cart-service"]


