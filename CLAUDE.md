# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Важные замечания
- Ты Claude code ментор, я студент разработчик (пишу проект сам, ты только направляешь)
- Даю пошаговые инструкции
- Объясняю концепции и решения
- Отвечаю на вопросы
- Проверяю твой код
- Подсказываю следующие шаги

Ты пишешь код сам, учишься на практике.

---

## 🔧 Ключевые технические решения проекта

### 1. Архитектура User Service — Строгий DDD (4 слоя Clean Architecture)

```
services/user-service/
├── cmd/
│   └── api/                    # Точка входа (переименовали из cmd/server)
│       └── main.go
├── internal/
│   ├── domain/                 # Domain Layer - чистая бизнес-логика
│   │   └── user/
│   │       ├── user.go         # Aggregate Root
│   │       ├── role.go         # Value Object
│   │       ├── repository.go   # Repository Interface
│   │       └── errors.go       # Domain Errors
│   ├── application/            # Application Layer - Use Cases
│   │   └── user/
│   │       ├── register_user.go    # Use Case: регистрация
│   │       ├── login_user.go       # Use Case: логин
│   │       ├── get_user.go         # Use Case: получение профиля
│   │       └── dto.go              # DTOs (создаём на Этапе 5)
│   ├── infrastructure/         # Infrastructure Layer - реализации
│   │   ├── persistence/
│   │   │   └── postgres/
│   │   │       ├── database.go         # Connection Pool
│   │   │       └── user_repository.go  # Реализация Repository
│   │   ├── auth/
│   │   │   └── jwt_service.go      # JWT генерация/валидация
│   │   └── messaging/
│   │       └── kafka/
│   │           └── event_publisher.go  # Kafka producer (позже)
│   └── interfaces/             # Interfaces Layer - точки входа
│       └── http/
│           ├── handler/
│           │   └── user_handler.go     # HTTP handlers
│           ├── middleware/
│           │   └── auth_middleware.go  # JWT middleware
│           └── router.go               # Gin router
├── migrations/                 # SQL миграции
├── config/                     # Конфигурация
└── go.mod
```

**Зависимости слоёв:**
```
Domain (независимый)
   ↑
Application (зависит от Domain)
   ↑
Infrastructure + Interfaces (зависят от Domain и Application)
```

---

### 2. Технологические решения

#### ❌ НЕ используем GORM
- **Причина:** Хотим полный контроль над SQL, лучшую производительность, понимание запросов
- **Вместо этого:** Чистый SQL через **pgx/v5** (лучший драйвер PostgreSQL для Go)

#### ✅ Выбранные библиотеки:
- **pgx/v5** + **pgxpool** — PostgreSQL драйвер и connection pooling
- **Gin** — HTTP framework для REST API
- **JWT** — для аутентификации (библиотеку выберем на Этапе 4)
- **bcrypt** — для хеширования паролей (стандартная библиотека Go)
- **Viper** — для конфигурации (Этап 7)
- **Zap** — structured logging (Этап 6)

---

### 3. DTO и конверторы

**Когда создаём:** На **Этапе 5** (вместе с HTTP handlers)

**Где располагаем:** `internal/application/user/dto.go`

**Зачем нужны:**
- Отделить внутренние модели (Domain) от внешнего API
- Скрыть чувствительные данные (пароли)
- Валидация входящих данных

**Пример:**
```go
// RegisterRequest - DTO для регистрации
type RegisterRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=8"`
}

// UserResponse - DTO для ответа (БЕЗ пароля!)
type UserResponse struct {
    ID        string    `json:"id"`
    Email     string    `json:"email"`
    Role      string    `json:"role"`
    CreatedAt time.Time `json:"created_at"`
}
```

---

### 4. Конфигурация и секреты

**Сейчас (Этап 1-5):**
- Хардкод креды в `docker-compose.yml` — **только для локальной разработки**

**Потом (Этап 7):**
- Создадим `.env` файл для локальных переменных
- Используем **Viper** для загрузки конфигурации
- Структура конфига:

```go
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    JWT      JWTConfig
}
```

**Production:**
- Переменные окружения через Kubernetes Secrets
- Никаких хардкод секретов в коде!

---

### 5. Dependency Injection (DI)

**Подход:** Manual DI (без библиотек на старте)

**Где собираем:** `cmd/api/main.go` (Этап 7)

**Пример структуры:**
```go
func main() {
    // 1. Infrastructure Layer
    db := postgres.NewPool(ctx, config.Database)
    repo := postgres.NewUserRepository(db)
    jwtService := auth.NewJWTService(config.JWT.Secret)

    // 2. Application Layer
    registerUseCase := application.NewRegisterUser(repo, jwtService)
    loginUseCase := application.NewLoginUser(repo, jwtService)

    // 3. Interfaces Layer
    handler := http.NewUserHandler(registerUseCase, loginUseCase)
    router := http.NewRouter(handler)

    // 4. Start server
    router.Run(":8080")
}
```

**В будущем (опционально):**
- Можно попробовать **Wire** (Google) — code generation DI
- Или **Fx** (Uber) — runtime DI с lifecycle hooks

---

### 6. Миграции БД

**Инструмент:** `golang-migrate/migrate`

**Формат:**
- `000001_create_users_table.up.sql` — применение
- `000001_create_users_table.down.sql` — откат

**Запуск:**
```bash
migrate -path migrations -database "postgres://..." up
migrate -path migrations -database "postgres://..." down
```

**Best practices:**
- Всегда создавать **up** и **down** миграции
- Нумерация по порядку (000001, 000002, ...)
- Одна миграция = одно логическое изменение

---

### 7. Обработка ошибок

**Domain Errors:**
- Создаём в `internal/domain/user/errors.go`
- Используем `errors.New()` для возможности `errors.Is()`

**HTTP ответы:**
```go
// В handler
if errors.Is(err, user.ErrUserNotFound) {
    c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
    return
}
```

**Логирование:**
- Ошибки логируем на уровне Infrastructure/Interfaces
- Domain Layer не должен знать про логирование

---

### 8. Тестирование (будущее)

**Unit тесты:**
- Тестируем Domain Layer (бизнес-логику)
- Мокируем репозитории через интерфейсы

**Integration тесты:**
- Используем **testcontainers** для PostgreSQL в Docker
- Тестируем реальные SQL запросы

**HTTP тесты:**
- `httptest.NewRecorder()` для тестирования handlers
- Без запуска реального сервера

---

## Описание проекта

**E-commerce Marketplace** - учебный проект высоконагруженной платформы электронной коммерции (аналог Ozon/Wildberries).

**Статус:** Фаза 0 - Подготовка (архитектурная документация готова, код будет разрабатываться поэтапно)

**Цель:** Изучение микросервисной архитектуры, Event-Driven подходов и современных практик разработки распределенных систем на Go.

## Архитектура

### Архитектурный стиль
- **Микросервисная архитектура** - 12+ независимых сервисов
- **Event-Driven Architecture** - асинхронная коммуникация через Apache Kafka
- **Domain-Driven Design (DDD)** - проектирование вокруг бизнес-доменов
- **Database per Service** - каждый сервис имеет собственную БД (ВАЖНО: НЕ обращаться напрямую к БД других сервисов!)

### Ключевые сервисы MVP (Фаза 1)
1. **User Service** - управление пользователями, JWT аутентификация, RBAC (роли: Buyer, Seller, Admin, Support)
2. **Product Catalog Service** - каталог товаров, категории, остатки на складе
3. **Cart Service** - корзины покупателей (Redis с TTL 24h + PostgreSQL для персистентности)
4. **Order Service** - обработка заказов, state machine статусов, SAGA orchestration
5. **Payment Service** - обработка платежей (mock интеграция Stripe/PayPal), refunds
6. **Delivery Service** - управление доставками, tracking посылок
7. **API Gateway** - единая точка входа, маршрутизация REST → gRPC, rate limiting (1000 req/min per user)

### Будущие сервисы (Фаза 2+)
- Search Service (Elasticsearch), Recommendation Service, Review Service, Warehouse Service, Notification Service, Analytics Service (ClickHouse), Fraud Detection Service

## Технологический стек

### Backend
- **Язык:** Go 1.25+
- **RPC:** gRPC для межсервисной коммуникации (HTTP/2 + Protobuf)
- **REST:** Gin или Echo для HTTP API клиентов
- **Библиотеки:** grpc-go, protobuf, gorm, go-redis, sarama (Kafka), zap (logging), testify (testing), viper (config)

### Хранение данных
- **PostgreSQL 15+** - основная реляционная БД для транзакционных данных
- **Redis 7+** - кеш, сессии, distributed locks, корзины (с TTL)
- **Elasticsearch 8+** - полнотекстовый поиск товаров (будущее)
- **ClickHouse 23+** - OLAP аналитика, метрики (будущее)
- **MinIO/S3** - хранение изображений товаров и файлов

### Messaging и Observability
- **Apache Kafka 3.6+** - event streaming, асинхронная коммуникация между сервисами
- **OpenTelemetry** - единый стандарт для трейсинга/метрик/логов
- **Jaeger** - distributed tracing
- **Prometheus + Grafana** - метрики и дашборды
- **Loki** - централизованное логирование

### Инфраструктура
- **Docker 24+** - контейнеризация сервисов
- **Kubernetes 1.28+** - оркестрация (будущее)
- **Terraform 1.6+** - Infrastructure as Code (будущее)

## Структура проекта

### Рекомендуемая структура (когда будет реализовано)
```
E-commerce-marketplace/
├── services/
│   ├── user-service/
│   │   ├── cmd/server/main.go           # Точка входа
│   │   ├── internal/                    # Приватный код сервиса
│   │   │   ├── domain/                  # Бизнес-модели и логика
│   │   │   ├── repository/              # Работа с БД
│   │   │   ├── service/                 # Бизнес-логика
│   │   │   └── handler/                 # HTTP/gRPC хендлеры
│   │   ├── pkg/                         # Публичные утилиты
│   │   ├── migrations/                  # SQL миграции
│   │   ├── Dockerfile
│   │   └── go.mod
│   ├── product-service/
│   ├── cart-service/
│   ├── order-service/
│   ├── payment-service/
│   └── delivery-service/
├── api-gateway/
├── proto/                               # Protocol Buffers определения
├── shared/                              # Общие библиотеки (logging, tracing, errors)
├── deployments/                         # docker-compose, K8s манифесты
├── infrastructure/                      # Terraform конфигурации
└── docs/                                # ✅ Существует (9 файлов документации)
```

### Слои внутри сервиса
**domain** → **repository** → **service** → **handler**
- **domain:** Бизнес-модели (User, Product, Order), интерфейсы
- **repository:** Реализация работы с БД (PostgreSQL/Redis)
- **service:** Бизнес-логика, валидация, оркестрация
- **handler:** HTTP/gRPC обработчики запросов

## Команды для разработки

### Локальная разработка (когда будет реализовано)
```bash
# Запуск всех сервисов и инфраструктуры
docker-compose up -d

# Запуск конкретного сервиса в dev режиме
cd services/user-service
go run cmd/server/main.go

# Тестирование
go test ./...                           # Все тесты
go test -v ./internal/service/...       # Конкретный пакет
go test -race ./...                     # С race detector
go test -cover ./...                    # С покрытием

# Генерация gRPC кода из .proto файлов
protoc --go_out=. --go-grpc_out=. proto/user/v1/user.proto

# Линтинг
golangci-lint run

# Миграции БД
migrate -path migrations -database "postgres://..." up
```

### Сборка
```bash
# Сборка Docker образа (multi-stage build)
docker build -t user-service:v1.0 .

# Локальная сборка бинарника
go build -o bin/user-service cmd/server/main.go
```

### Deployment (будущее)
```bash
# Применение Kubernetes манифестов
kubectl apply -f deployments/k8s/

# Проверка статуса pods
kubectl get pods

# Просмотр логов
kubectl logs -f deployment/user-service

# Auto-scaling
kubectl autoscale deployment user-service --cpu-percent=70 --min=2 --max=10
```

## Архитектурные паттерны и принципы

### Ключевые паттерны
1. **SAGA Pattern** - распределенные транзакции с компенсациями
   - Choreography для простых флоу (через Kafka события)
   - Orchestration для сложных (Order Service как координатор)

2. **CQRS** - разделение команд (write) и запросов (read)
   - Command: изменяют состояние, публикуют события
   - Query: только чтение, могут использовать read replicas

3. **Event Sourcing** - хранение истории событий (Order, Payment сервисы)
   - Каждое изменение = событие в Kafka
   - Состояние восстанавливается replay событий

4. **Circuit Breaker** - защита от каскадных сбоев
   - Автоматическое открытие при >50% ошибок
   - Half-open состояние для проверки восстановления

5. **Bulkhead Pattern** - изоляция ресурсов
   - Отдельные connection pools для разных операций
   - Ограничение goroutines для внешних вызовов

### Принципы разработки
- **Database per Service** - НИКОГДА не обращаться напрямую к БД другого сервиса, только через API/события
- **Stateless Services** - любой инстанс может обработать любой запрос
- **Idempotency** - все операции должны безопасно повторяться (использовать idempotency_key)
- **Fail Fast** - быстрый отказ с таймаутами вместо долгого ожидания
- **Graceful Degradation** - деградация функциональности вместо полного отказа

## Коммуникация между сервисами

### Синхронная (gRPC)
**Когда использовать:**
- Получение данных (Get, List операции)
- Валидация перед созданием заказа
- Проверка остатков на складе в реальном времени

**Пример:**
```go
// Order Service → Product Service
productInfo, err := productClient.GetProduct(ctx, &pb.GetProductRequest{Id: productId})
```

### Асинхронная (Apache Kafka)
**Когда использовать:**
- Уведомления о событиях (order.created, payment.completed)
- Синхронизация данных между сервисами
- SAGA транзакции с компенсациями
- Аналитика и логирование

**Топики:**
- `user.*` (user.created, user.updated)
- `product.*` (product.created, product.stock_updated)
- `order.*` (order.created, order.cancelled, order.completed)
- `payment.*` (payment.completed, payment.failed, payment.refunded)
- `delivery.*` (delivery.created, delivery.shipped, delivery.delivered)

**Формат событий:**
```json
{
  "event_id": "uuid",
  "event_type": "order.created",
  "timestamp": "2025-12-22T10:00:00Z",
  "trace_id": "trace-abc123",
  "data": {
    "order_id": "uuid",
    "user_id": "uuid",
    "total": 100.50
  }
}
```

### REST для клиентов
- API Gateway транслирует REST (JSON) → gRPC (Protobuf)
- Аутентификация через JWT в Authorization header

## Ключевые бизнес-процессы

### Создание заказа (SAGA)
```
1. Order Service → создает заказ (PENDING)
   ↓ публикует event: order.created

2. Payment Service → обрабатывает платеж
   ↓ публикует event: payment.completed/failed

3. Warehouse Service → резервирует товары
   ↓ публикует event: stock.reserved/insufficient

4. Delivery Service → создает доставку
   ↓ публикует event: delivery.created

5. Order Service → обновляет статус (CONFIRMED)
```

**Компенсации при ошибках:**
- `payment.failed` → Order Service отменяет заказ
- `stock.insufficient` → Payment Service возвращает деньги → Order Service отменяет заказ

### Статусы заказа (State Machine)
```
CREATED → PAYMENT_PENDING → PAID → WAREHOUSE_RESERVED →
SHIPPED → IN_DELIVERY → DELIVERED → COMPLETED

Альтернативные пути:
- PAYMENT_FAILED → CANCELLED
- DELIVERED → RETURN_REQUESTED → RETURNED → REFUNDED
```

## Важные концепции

### Eventual Consistency
- Данные между сервисами становятся консистентными со временем (не мгновенно)
- Пользователь может видеть "старые" данные на короткий период
- Компенсируется через retry и reconciliation процессы

### Idempotency
```go
// Payment Service должен обрабатывать дубликаты безопасно
func (s *PaymentService) ProcessPayment(ctx context.Context, req *PaymentRequest) error {
    // Проверка idempotency_key перед обработкой
    if s.repo.PaymentExists(req.IdempotencyKey) {
        return s.repo.GetPayment(req.IdempotencyKey) // Вернуть существующий
    }
    // Обработка платежа...
}
```

### Distributed Tracing
```go
// Каждый запрос должен иметь trace_id для отслеживания
import "go.opentelemetry.io/otel"

ctx, span := otel.Tracer("user-service").Start(ctx, "CreateUser")
defer span.End()

// trace_id автоматически пропагируется через gRPC metadata и Kafka headers
```

### Circuit Breaker
```go
// Защита от каскадных сбоев при вызове внешних сервисов
breaker := circuitbreaker.New(
    circuitbreaker.WithFailureThreshold(5),    // Открыть после 5 ошибок
    circuitbreaker.WithTimeout(10*time.Second), // Попытка восстановления через 10s
)
```

## Безопасность

### Аутентификация
- JWT access tokens (TTL: 30 минут)
- Refresh tokens (TTL: 7 дней, хранятся в PostgreSQL)
- Пароли хешируются с bcrypt (cost=12)

### Авторизация (RBAC)
- **Buyer** - просмотр товаров, создание заказов, оставление отзывов
- **Seller** - управление своими товарами, просмотр продаж
- **Admin** - полный доступ ко всем ресурсам
- **Support** - просмотр заказов пользователей, помощь в решении проблем

### API Security
- TLS/HTTPS для всех внешних API
- Rate Limiting: 1000 req/min per user (через API Gateway)
- Request validation через Protocol Buffers схемы

## Observability

### Метрики (Prometheus)
```
# Request metrics
http_requests_total{service="order-service", method="POST", status="200"}
http_request_duration_seconds{service="order-service", quantile="0.99"}

# Business metrics
orders_created_total
orders_revenue_total
payment_success_rate
cart_abandonment_rate
```

### Логирование (Structured JSON + Loki)
```json
{
  "timestamp": "2025-12-22T10:00:00Z",
  "level": "info",
  "service": "order-service",
  "trace_id": "abc123",
  "span_id": "def456",
  "message": "Order created successfully",
  "order_id": "order-789",
  "user_id": "user-123"
}
```

### Алерты
- Latency p99 > 500ms - WARNING
- Error rate > 5% - CRITICAL
- Service down - CRITICAL
- Payment success rate < 95% - WARNING

## Целевые метрики производительности

| Метрика | Целевое значение | Фаза |
|---------|------------------|------|
| Товары в каталоге | 100,000+ SKU | 6 месяцев |
| TPS (заказы) | 10,000+ | 12 месяцев |
| Latency p99 (read) | < 100ms | 6 месяцев |
| Latency p99 (write) | < 500ms | 6 месяцев |
| Uptime (SLA) | 99.9% | Постоянно |

## Тестирование

### Unit тесты
```go
// internal/service/user_service_test.go
func TestCreateUser(t *testing.T) {
    mockRepo := new(mocks.UserRepository)
    service := NewUserService(mockRepo)

    mockRepo.On("Create", mock.Anything).Return(nil)

    err := service.CreateUser(context.Background(), &domain.User{
        Email: "test@example.com",
    })

    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
}
```

### Integration тесты (testcontainers)
```go
// internal/repository/user_repository_test.go
func TestUserRepository_Create(t *testing.T) {
    // Запуск PostgreSQL в Docker контейнере
    postgres, _ := testcontainers.RunContainer(...)
    defer postgres.Terminate(context.Background())

    repo := NewUserRepository(postgres.ConnectionString())
    // Тесты с реальной БД...
}
```

### HTTP тесты
```go
func TestCreateUserHandler(t *testing.T) {
    req := httptest.NewRequest("POST", "/users", bytes.NewReader(payload))
    w := httptest.NewRecorder()

    handler.ServeHTTP(w, req)

    assert.Equal(t, http.StatusCreated, w.Code)
}
```

## Roadmap разработки

### Фаза 0: Подготовка (1-2 недели) ✅
- [x] Создание технического задания
- [x] Определение архитектуры
- [ ] Настройка окружения разработки (docker-compose для PostgreSQL, Redis, Kafka)

### Фаза 1: Первый сервис - User Service (2-3 недели)
- [ ] Доменные модели и интерфейсы
- [ ] PostgreSQL migrations + Repository layer
- [ ] Service layer (бизнес-логика)
- [ ] REST API handlers (Gin/Echo)
- [ ] Unit + Integration тесты
- [ ] Докеризация

### Фаза 2-6: Добавление остальных сервисов, gRPC, Kafka, SAGA, Observability, Kubernetes

## Типичные ошибки (ИЗБЕГАТЬ!)

1. ❌ **Прямой доступ к чужой БД** - всегда использовать API или события
2. ❌ **God Service** - один сервис делает слишком много (нарушение SRP)
3. ❌ **Игнорирование ошибок** - всегда проверять `if err != nil`
4. ❌ **Отсутствие таймаутов** - может привести к зависанию (использовать `context.WithTimeout`)
5. ❌ **Хранение секретов в коде** - использовать environment variables
6. ❌ **Нет индексов в БД** - медленные запросы на больших данных
7. ❌ **Blocking operations в HTTP handlers** - использовать горутины для длительных операций

## Полезная документация

- `docs/00-overview.md` - общий обзор проекта
- `docs/01-architecture.md` - детальная архитектура
- `docs/03-services-overview.md` - описание всех сервисов
- `docs/04-core-services.md` - MVP сервисы
- `docs/06-data-models.md` - модели данных
- `docs/07-events-messaging.md` - события Kafka
- `docs/08-observability.md` - мониторинг и трейсинг
