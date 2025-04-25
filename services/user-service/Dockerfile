FROM golang:1.24.1-alpine AS builder

WORKDIR /build
COPY go.mod ./
COPY services/user-service/go.mod services/user-service/go.sum ./services/user-service/
COPY pkg/proto/user/ ./pkg/proto/user/

WORKDIR /build/services/user-service
RUN go mod download

WORKDIR /build
COPY . .

WORKDIR /build/services/user-service/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/user-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/user-service /app/user-service

ENV GRPC_PORT=${GRPC_PORT}
EXPOSE ${GRPC_PORT}
CMD ["./user-service"]
