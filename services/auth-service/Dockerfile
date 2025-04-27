FROM golang:1.24.1-alpine AS builder

WORKDIR /build
COPY go.mod ./
COPY services/auth-service/go.mod services/auth-service/go.sum ./services/auth-service/
COPY proto/auth/ ./proto/auth/

WORKDIR /build/services/auth-service
RUN go mod download

WORKDIR /build
COPY . .

WORKDIR /build/services/auth-service/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/auth-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/auth-service /app/auth-service

ENV GRPC_PORT=${GRPC_PORT}
EXPOSE ${GRPC_PORT}
CMD ["./auth-service"]
