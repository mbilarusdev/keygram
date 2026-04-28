FROM golang:1.26.2-alpine AS builder

WORKDIR /app

# Устанавливаем необходимые системные зависимости
RUN apk add --no-cache git

# Кэшируем зависимости Go
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники и собираем
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /keygram-backend ./main.go

# Финальный легковесный образ
FROM alpine:latest

WORKDIR /root/

# Копируем бинарник и миграции из билдера
COPY --from=builder /keygram-backend .
COPY --from=builder /app/migrations ./migrations

# Открываем порт
EXPOSE 8080

# Запускаем приложение
CMD ["./keygram-backend"]