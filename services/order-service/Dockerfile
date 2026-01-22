FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git ca-certificates tzdata
WORKDIR /app
COPY go.work go.work.sum* ./
COPY pkg/ ./pkg/
COPY services/order-service/ ./services/order-service/
WORKDIR /app/services/order-service
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/bin/order-service ./cmd/main.go

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata && addgroup -g 1000 appgroup && adduser -u 1000 -G appgroup -D appuser
WORKDIR /app
COPY --from=builder /app/bin/order-service .
USER appuser
EXPOSE 8085
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 CMD wget --no-verbose --tries=1 --spider http://localhost:8085/health || exit 1
ENTRYPOINT ["./order-service"]


