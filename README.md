# gRPC Auth Service (SSO)

Сервис аутентификации на Go с gRPC-интерфейсом. Реализует регистрацию, вход и проверку прав администратора. Поддерживает мультитенантность: каждое приложение использует собственный секрет для подписи JWT.

## Возможности

- Регистрация и вход по email + пароль
- JWT-токены, подписанные per-app секретом
- Проверка флага `is_admin` у пользователя
- Валидация входных данных (формат email, минимальная длина пароля)
- Структурированное логирование через `slog` с режимами `local / dev / prod`
- Миграции БД через отдельный бинарник
- Graceful shutdown по SIGINT / SIGTERM
- Per-request таймаут через gRPC unary interceptor

## Стек

| Слой | Технология |
|---|---|
| Транспорт | gRPC (google.golang.org/grpc) |
| Хранилище | SQLite (mattn/go-sqlite3) |
| Токены | JWT HS256 (golang-jwt/jwt v5) |
| Миграции | golang-migrate/migrate v4 |
| Конфигурация | YAML + env vars (cleanenv) |

## Структура проекта

```
.
├── docker-compose.yml
├── protos/                         # Protobuf-определения и сгенерированный Go-код
│   └── proto/sso.proto
└── sso/
    ├── cmd/
    │   ├── sso/main.go             # Точка входа сервиса
    │   └── migrator/main.go        # Утилита запуска миграций
    ├── config/
    │   ├── local.yaml
    │   └── docker.yaml
    ├── migrations/                 # SQL-миграции (up/down)
    ├── Dockerfile
    └── internal/
        ├── app/                    # Сборка приложения (wiring)
        ├── config/                 # Загрузка конфигурации
        ├── domain/models/          # Доменные модели User, App
        ├── grpc/auth/              # gRPC-хендлеры + валидация
        ├── lib/
        │   ├── jwt/                # Генерация JWT
        │   └── logger/             # slog-хелперы
        ├── services/auth/          # Бизнес-логика
        └── storage/sqlite/         # Реализация хранилища
```

## Быстрый старт

### Вариант 1 — Docker Compose

```bash
docker compose up --build
```

Мигратор применит схему, затем поднимется сервис на порту `44044`.

### Вариант 2 — Локальный запуск

**Требования:** Go 1.21+, gcc (нужен для CGO/sqlite3)

```bash
cd sso

# 1. Применить миграции
go run ./cmd/migrator \
  --storage-path=./storage/sso.db \
  --migrations-path=./migrations \
  --migrations-table=migrations

# 2. Запустить сервис
go run ./cmd/sso --config ./config/local.yaml
```

## Конфигурация

Путь к конфигу задаётся флагом или переменной окружения:

```bash
./sso --config ./config/local.yaml
# или
CONFIG_PATH=./config/local.yaml ./sso
```

Параметры конфига:

```yaml
env: "local"          # local | dev | prod  (влияет на формат логов)
storage_path: "./storage/sso.db"
token_ttl: 1h         # TTL выдаваемых JWT
grpc:
  port: 44044
  timeout: 10s        # Максимальное время выполнения одного запроса
```

## gRPC API

Proto-файл: [`protos/proto/sso.proto`](protos/proto/sso.proto)

### Register

Создаёт нового пользователя. Возвращает его `user_id`.

```protobuf
rpc Register (RegisterRequest) returns (RegisterResponse);

message RegisterRequest {
  string email    = 1;  // обязательно, валидный email
  string password = 2;  // обязательно, минимум 6 символов
}
message RegisterResponse {
  int64 user_id = 1;
}
```

| Код | Причина |
|---|---|
| `OK` | Пользователь создан |
| `ALREADY_EXISTS` | Email уже зарегистрирован |
| `INVALID_ARGUMENT` | Пустой email / невалидный формат / короткий пароль |

### Login

Аутентифицирует пользователя, возвращает JWT.

```protobuf
rpc Login (LoginRequest) returns (LoginResponse);

message LoginRequest {
  string email    = 1;
  string password = 2;
  int32  app_id   = 3;  // ID приложения (определяет секрет подписи JWT)
}
message LoginResponse {
  string token = 1;
}
```

| Код | Причина |
|---|---|
| `OK` | Токен выдан |
| `INVALID_ARGUMENT` | Неверные credentials или невалидный запрос |
| `INTERNAL` | Ошибка сервера |

JWT содержит claims: `uid`, `email`, `app_id`, `exp`.

### IsAdmin

Проверяет, является ли пользователь администратором.

```protobuf
rpc IsAdmin (IsAdminRequest) returns (IsAdminResponse);

message IsAdminRequest {
  int64 user_id = 1;
}
message IsAdminResponse {
  bool is_admin = 1;
}
```

| Код | Причина |
|---|---|
| `OK` | Флаг возвращён |
| `NOT_FOUND` | Пользователь не найден |
| `INVALID_ARGUMENT` | `user_id` равен 0 |

## Тесты

```bash
cd sso
go test ./...
```

Покрытие:
- `internal/services/auth` — юнит-тесты бизнес-логики с мок-хранилищем
- `internal/grpc/auth` — тесты валидации gRPC-хендлеров
- `internal/storage/sqlite` — интеграционные тесты против in-memory SQLite

## Добавление нового приложения

Приложения хранятся в таблице `apps`. Добавьте запись вручную:

```sql
INSERT INTO apps (name, secret) VALUES ('my-app', 'super-secret-key');
```

Полученный `id` передавайте в запросе `Login` как `app_id`.