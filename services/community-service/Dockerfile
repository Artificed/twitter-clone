FROM golang:1.24.1-alpine AS builder

WORKDIR /build
COPY go.mod ./
COPY services/community-service/go.mod services/community-service/go.sum ./services/community-service/

WORKDIR /build/services/community-service
RUN go mod download

WORKDIR /build
COPY . .

WORKDIR /build/services/community-service/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/community-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/community-service /app/community-service

CMD ["./community-service"]