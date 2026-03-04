# Subscription API

REST-сервис для обработки данных о подписках пользователей.

## Запуск
```bash
cp .env.example .env
make up
make migrate-up
```

Сервис доступен на `http://localhost:8080`

Swagger UI: `http://localhost:8080/swagger/index.html`

## Команды
```bash
make up             # запуск контейнеров
make down           # остановка контейнеров
make migrate-up     # применить миграции
make migrate-down   # откатить миграции
make build          # сборка бинарника
make run            # сборка + запуск локально
make test           # запуск тестов
make format         # fmt + vet + lint
make swag           # генерация swagger docs
```


