# Stage 1: Static Go binary build
FROM golang:1.25-alpine AS builder

WORKDIR /app

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

ARG SERVICE
COPY pkg/ ./pkg/
COPY sql/migrations/ ./sql/migrations/
COPY ${SERVICE}/ ./${SERVICE}/

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/service "./${SERVICE}"

# Stage 2: Minimal runtime image
FROM alpine:3.21

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata && \
    adduser -D -g '' appuser && \
    mkdir -p /app/uploads && \
    chown -R appuser:appuser /app/uploads

USER appuser

COPY --from=builder /bin/service /app/service

ENTRYPOINT ["/app/service"]
