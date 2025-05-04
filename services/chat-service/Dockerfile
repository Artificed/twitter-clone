FROM golang:1.24.1-alpine AS builder

WORKDIR /build
COPY go.mod ./
COPY services/chat-service/go.mod services/chat-service/go.sum ./services/chat-service/
COPY proto/chat/ ./proto/chat/

WORKDIR /build/services/chat-service
RUN go mod download

WORKDIR /build
COPY . .

WORKDIR /build/services/chat-service/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/chat-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/chat-service /app/chat-service

ENV GRPC_PORT=${GRPC_PORT}
EXPOSE ${GRPC_PORT}
CMD ["./chat-service"]