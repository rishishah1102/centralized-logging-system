# Stage 1: Build
FROM golang:1.24.5-alpine AS builder
WORKDIR /app
COPY ./go.mod go.sum ./
COPY ./pkg/ pkg/
COPY ./services/log-server/ services/log-server/
RUN go build -o log-server-service services/log-server/main.go

# Stage 2: Run
FROM alpine:3.22
WORKDIR /app
COPY --from=builder /app/log-server-service .
EXPOSE 8080
CMD ["./log-server-service"]
