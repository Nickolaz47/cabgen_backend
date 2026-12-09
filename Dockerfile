# Build
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o api ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o worker-email ./cmd/worker-email

# Runtime
FROM gcr.io/distroless/static-debian13

WORKDIR /app

COPY --from=builder /app/api .
COPY --from=builder /app/worker-email .
COPY --from=builder /app/internal/translation/active ./internal/translation/active
COPY --from=builder /app/jsons ./jsons

EXPOSE 8080

CMD ["./api"]