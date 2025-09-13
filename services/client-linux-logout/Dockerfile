# Stage 1: Build
FROM golang:1.24.5-alpine AS builder
WORKDIR /app
COPY ./go.mod go.sum ./
COPY ./pkg/ pkg/
COPY ./services/client-linux-logout/ services/client-linux-logout/
RUN go build -o client-linux-logout-service services/client-linux-logout/main.go

# Stage 2: Run
FROM alpine:3.22
WORKDIR /app
COPY --from=builder /app/client-linux-logout-service .
EXPOSE 3002
CMD ["./client-linux-logout-service"]
