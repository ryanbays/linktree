# Build stage
FROM golang:1.26.3 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o app .

# Runtime stage
FROM alpine:latest

RUN mkdir -p /var/www

WORKDIR /root/

COPY --from=builder /app/app .

COPY --from=builder /app/www /var/www

EXPOSE 8080

CMD ["./app"]
