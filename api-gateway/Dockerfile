FROM golang:1.24.1-alpine AS builder

WORKDIR /build
COPY go.mod ./
COPY api-gateway/go.mod api-gateway/go.sum ./api-gateway/
COPY pkg/proto/user/ ./pkg/proto/user/

WORKDIR /build/api-gateway
RUN go mod download

WORKDIR /build
COPY . .

WORKDIR /build/api-gateway/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /app/api-gateway .

FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/api-gateway /app/api-gateway

ENV GATEWAY_HTTP_PORT=${GATEWAY_HTTP_PORT}
EXPOSE ${GATEWAY_HTTP_PORT}
CMD ["./api-gateway"]
