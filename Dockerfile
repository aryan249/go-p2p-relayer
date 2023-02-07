FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /relayer ./cmd/relayer

FROM alpine:3.19
COPY --from=builder /relayer /usr/local/bin/relayer
EXPOSE 9000
ENTRYPOINT ["relayer"]
