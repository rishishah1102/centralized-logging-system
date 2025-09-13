# Stage 1: Build
FROM golang:1.24.5-alpine AS builder
WORKDIR /app
COPY ./go.mod go.sum ./
COPY ./pkg/ pkg/
COPY ./services/log-collector/ services/log-collector/
RUN go build -o log-collector-service services/log-collector/main.go

# Stage 2: Run
FROM alpine:3.22
WORKDIR /app
COPY --from=builder /app/log-collector-service .
EXPOSE 3002
CMD ["./log-collector-service"]
