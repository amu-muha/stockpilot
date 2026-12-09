# Builder stage
FROM golang:1.26-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /stockpilot-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /stockpilot-seed ./cmd/seed

# Runner stage
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app
COPY --from=builder /stockpilot-api /app/stockpilot-api
COPY --from=builder /stockpilot-seed /app/stockpilot-seed

USER appuser
EXPOSE 8080

ENTRYPOINT ["/app/stockpilot-api"]

