FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod tidy
RUN go build -o sensor-service main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/sensor-service .
EXPOSE 8082
CMD ["./sensor-service"]