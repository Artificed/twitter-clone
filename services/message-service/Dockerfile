FROM golang:1.24.1-alpine AS builder

WORKDIR /build
COPY go.mod ./
COPY services/message-service/go.mod services/message-service/go.sum ./services/message-service/

WORKDIR /build/services/message-service
RUN go mod download

WORKDIR /build
COPY . .

WORKDIR /build/services/message-service/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/message-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/message-service /app/message-service

CMD ["./message-service"]