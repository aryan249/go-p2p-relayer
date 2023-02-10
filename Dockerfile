FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /relayer ./cmd/relayer

FROM alpine:3.19

RUN apk add --no-cache ca-certificates

COPY --from=builder /relayer /usr/local/bin/relayer
COPY config/config.yaml /etc/relayer/config.yaml

EXPOSE 9000

ENTRYPOINT ["relayer"]
CMD ["start", "--config", "/etc/relayer/config.yaml"]
