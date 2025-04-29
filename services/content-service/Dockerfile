FROM golang:1.24.1-alpine AS builder

WORKDIR /build
COPY go.mod ./
COPY services/content-service/go.mod services/content-service/go.sum ./services/content-service/
COPY proto/content/ ./proto/content/

WORKDIR /build/services/content-service
RUN go mod download

WORKDIR /build
COPY . .

WORKDIR /build/services/content-service/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/content-service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/content-service /app/content-service

ENV GRPC_PORT=${GRPC_PORT}
EXPOSE ${GRPC_PORT}
CMD ["./content-service"]
