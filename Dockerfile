FROM golang:1.24.2 AS builder

WORKDIR /app

# оптимизация для Docker кэш
COPY go.mod go.sum .
RUN go mod download

# копирование исходного кода и сборка
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main ./cmd

# финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates  file
WORKDIR /app
COPY --from=builder /app/main .
COPY --from=builder /app/.env .
# Копируем миграции и проверяем
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080
CMD ["./main"]