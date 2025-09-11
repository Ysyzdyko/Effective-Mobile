# Build stage
FROM golang:1.23-alpine AS builder
# Установка зависимостей для сборки
RUN apk add --no-cache git make
WORKDIR /app
# Копирование go mod файлов
COPY go.mod go.sum ./
RUN go mod download
# Копирование исходного кода
COPY . .
# Сборка приложения
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main cmd/app/main.go

# Final stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/
# Копирование скомпилированного приложения
COPY --from=builder /app/main .
COPY --from=builder /app/configs ./configs
# Копируем миграции в корень файловой системы для абсолютного пути
COPY --from=builder /app/migrations /migrations
RUN chmod -R 755 /migrations

# Установка временной зоны
ENV TZ=Europe/Moscow
EXPOSE 8080
CMD ["./main"]