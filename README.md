# User Management API

RESTful API для управления пользователями на Go с Gin и PostgreSQL.

# Клонирование и запуск
```
git clone https://github.com/your-username/webapp-go-api.git
cd webapp-go-api
go run main.go
```

## Технологии

- **Go** 1.21+
- **Gin** - Web framework
- **GORM** - ORM
- **PostgreSQL** - База данных
- **Docker** - Контейнеризация

## API Endpoints


`POST`  `/api/v1/users`  Создать пользователя
`GET`  `/api/v1/users`  Получить всех пользователей
`GET`  `/api/v1/users/:id`  Получить пользователя по ID
`PUT`  `/api/v1/users/:id`  Обновить пользователя
`DELETE`  `/api/v1/users/:id`  Удалить пользователя

## Конфигурация

Создайте `.env` файл:

```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=my_db
SSL_MODE=disable
```

## Запуск с Docker

```
docker-compose up -d
go run main.go
```
