# Stage 1: Build
FROM golang:1.24.5-alpine AS builder
WORKDIR /app
COPY ./go.mod go.sum ./
COPY ./pkg/ pkg/
COPY ./services/client-linux-login/ services/client-linux-login/
RUN go build -o client-linux-login-service services/client-linux-login/main.go

# Stage 2: Run
FROM alpine:3.22
WORKDIR /app
COPY --from=builder /app/client-linux-login-service .
EXPOSE 3002
CMD ["./client-linux-login-service"]
