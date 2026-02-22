FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY main.go .

RUN go build -o qbittorrent-cleaner main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/qbittorrent-cleaner .

CMD ["./qbittorrent-cleaner"]
