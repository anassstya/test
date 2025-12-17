# 1. Базовый образ Go
FROM golang:1.25-alpine

WORKDIR /app

# 2. Копируем манифесты и скачиваем зависимости
COPY go.mod go.sum ./
RUN go mod download

# 3. Устанавливаем swag
RUN go install github.com/swaggo/swag/cmd/swag@latest

# 4. Копируем весь проект
COPY . .

# 5. Генерируем документацию swagger
RUN swag init \
    -g cmd/main.go \
    -o ./docs

# 6. Собираем бинарник
RUN go build -o subscriptions-service cmd/main.go

EXPOSE 8080

CMD ["./subscriptions-service"]
