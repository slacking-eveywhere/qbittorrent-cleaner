FROM golang:1.25-alpine AS builder

WORKDIR /qbittorrent-cleaner

COPY main.go .
COPY go.mod .
COPY internal internal

RUN go build -o qbittorrent-cleaner main.go

# Run container.
# Alpine because we need certificates for HTTPS requests to the qBittorrent API.
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /qbittorrent-cleaner/qbittorrent-cleaner .

CMD ["./qbittorrent-cleaner"]
