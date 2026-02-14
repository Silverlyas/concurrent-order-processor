# --- Stage 1: Builder ---
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Устанавливаем git
RUN apk add --no-cache git

# МАГИЯ ТУТ: go.sum* позволяет файлу отсутствовать, если зависимостей нет
COPY go.mod go.sum* ./
RUN go mod download

# Копируем код
COPY . .

# Собираем
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/app/main.go

# --- Stage 2: Runner ---
FROM alpine:latest

WORKDIR /app

# Сертификаты и юзер
RUN apk --no-cache add ca-certificates && \
    addgroup -S appgroup && adduser -S appuser -G appgroup

# Копируем бинарник
COPY --from=builder /bin/app ./server

RUN chown appuser:appgroup ./server
USER appuser

EXPOSE 8080

CMD ["./server"]