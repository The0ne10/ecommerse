# 02 - Технологический стек

## Содержание
- [1. Обзор технологий](#1-обзор-технологий)
- [2. Backend разработка](#2-backend-разработка)
- [3. Хранение данных](#3-хранение-данных)
- [4. Обмен сообщениями](#4-обмен-сообщениями)
- [5. Observability](#5-observability)
- [6. Инфраструктура](#6-инфраструктура)

---

## 1. Обзор технологий

### 1.1 Стек на одной странице

| Категория | Технология | Версия | Назначение |
|-----------|-----------|--------|------------|
| **Язык** | Go | 1.25+ | Основной язык разработки |
| **RPC Framework** | gRPC | latest | Межсервисная коммуникация |
| **REST** | Gin / Echo | latest | HTTP API для клиентов |
| **Message Broker** | Apache Kafka | 3.6+ | Event streaming |
| **Primary DB** | PostgreSQL | 15+ | Транзакционные данные |
| **Cache** | Redis | 7+ | Кеш, сессии, блокировки |
| **Search** | Elasticsearch | 8+ | Полнотекстовый поиск |
| **Analytics** | ClickHouse | 23+ | OLAP, метрики |
| **Object Storage** | MinIO / S3 | latest | Хранение файлов |
| **Tracing** | Jaeger | latest | Distributed tracing |
| **Metrics** | Prometheus | latest | Сбор метрик |
| **Visualization** | Grafana | latest | Дашборды |
| **Logging** | Loki | latest | Централизованные логи |
| **Container** | Docker | 24+ | Контейнеризация |
| **Orchestration** | Kubernetes | 1.28+ | Оркестрация контейнеров |
| **IaC** | Terraform | 1.6+ | Infrastructure as Code |

---

## 2. Backend разработка

### 2.1 Go (Golang) 1.25+

**Почему Go?**

✅ **Высокая производительность** - компилируемый язык, близкий к C
✅ **Конкурентность из коробки** - goroutines и channels
✅ **Простота** - минимальный синтаксис, быстрое обучение
✅ **Статическая типизация** - меньше багов в production
✅ **Быстрая компиляция** - сборка всего проекта за секунды
✅ **Встроенный tooling** - go fmt, go test, go mod
✅ **Микросервисы** - идеально подходит для микросервисной архитектуры

**Ключевые библиотеки:**

| Библиотека | Назначение |
|-----------|------------|
| `grpc-go` | gRPC сервер и клиент |
| `protobuf` | Сериализация Protocol Buffers |
| `gin-gonic/gin` | HTTP фреймворк (альтернатива: `echo`) |
| `gorm` | ORM для PostgreSQL |
| `go-redis` | Redis клиент |
| `sarama` | Kafka клиент |
| `zap` | Структурированное логирование |
| `testify` | Тестирование (assertions, mocks) |
| `viper` | Управление конфигурацией |

### 2.2 gRPC

**Почему gRPC вместо REST для межсервисной коммуникации?**

✅ **Производительность** - HTTP/2 + Protocol Buffers (binary)
✅ **Типизация** - строгие контракты через .proto файлы
✅ **Streaming** - поддержка server/client/bidirectional streaming
✅ **Автогенерация кода** - клиенты и серверы генерируются автоматически
✅ **Меньше трафика** - protobuf компактнее JSON

**Пример определения сервиса:**

```protobuf
// user_service.proto
service UserService {
  rpc GetUser(GetUserRequest) returns (GetUserResponse);
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
  rpc ListUsers(ListUsersRequest) returns (stream User);
}
```

**Когда НЕ использовать gRPC:**
❌ Клиенты-браузеры (нет нативной поддержки)
❌ Публичные API (REST более стандартен)

### 2.3 REST API (HTTP/JSON)

**Используется для:**
- Взаимодействие с frontend (Web, Mobile)
- Публичные API для третьих сторон
- Вебхуки (webhooks)

**Фреймворк:** Gin или Echo

**API Gateway транслирует:**
```
Client (REST/JSON) → API Gateway → gRPC → Microservice
```

---

## 3. Хранение данных

### 3.1 PostgreSQL 15+

**Основная реляционная БД для транзакционных данных.**

**Почему PostgreSQL?**

✅ **ACID транзакции** - гарантия консистентности
✅ **Богатый функционал** - JSON, full-text search, GIS
✅ **Производительность** - отличные индексы (B-tree, GIN, GiST)
✅ **Расширяемость** - extensions (pg_trgm, uuid-ossp)
✅ **Зрелость** - проверенная технология с большим community

**Используется в:**
- User Service - пользователи, роли
- Product Catalog - товары, категории
- Order Service - заказы, история
- Payment Service - транзакции, платежи
- Delivery Service - доставки, адреса

**Важные фичи для проекта:**

| Фича | Применение |
|------|-----------|
| **JSONB** | Хранение гибких атрибутов товаров |
| **Индексы GIN** | Быстрый поиск по JSONB полям |
| **Partitioning** | Партиционирование больших таблиц (orders) |
| **Replication** | Master-Replica для read scaling |
| **Connection Pooling** | PgBouncer для эффективного использования соединений |

### 3.2 Redis 7+

**In-memory хранилище для кеша, сессий, очередей.**

**Почему Redis?**

✅ **Скорость** - все данные в RAM, microsecond latency
✅ **Универсальность** - строки, хеши, списки, sets, sorted sets
✅ **TTL** - автоматическое истечение ключей
✅ **Pub/Sub** - встроенный механизм подписки
✅ **Distributed locks** - с помощью RedLock алгоритма

**Применение:**

| Use Case | Структура данных | TTL |
|----------|------------------|-----|
| **Сессии пользователей** | Hash | 30 минут |
| **Корзины покупателей** | Hash | 24 часа |
| **Кеш товаров** | String (JSON) | 5 минут |
| **Rate limiting** | Counter + TTL | 1 минута |
| **Distributed locks** | String (RedLock) | 10 секунд |
| **Кеш результатов поиска** | String (JSON) | 1 минута |

**Eviction Policy:** `allkeys-lru` (удаление редко используемых ключей)

### 3.3 Elasticsearch 8+

**Полнотекстовый поиск и аналитика.**

**Почему Elasticsearch?**

✅ **Скорость поиска** - оптимизирован для поиска (inverted index)
✅ **Полнотекстовый поиск** - stemming, synonyms, fuzzy search
✅ **Фасетная фильтрация** - aggregations
✅ **Автокомплит** - ngrams, edge ngrams
✅ **Масштабируемость** - горизонтальное масштабирование через sharding

**Применение:**

**Search Service индексирует:**
- Названия товаров
- Описания товаров
- Категории и бренды
- Атрибуты (цвет, размер, и т.д.)

**Типичный запрос:**
```json
{
  "query": {
    "bool": {
      "must": [{"match": {"name": "iPhone"}}],
      "filter": [
        {"range": {"price": {"gte": 500, "lte": 1000}}},
        {"term": {"category": "electronics"}}
      ]
    }
  },
  "aggs": {
    "brands": {"terms": {"field": "brand"}},
    "price_ranges": {"range": {"field": "price", "ranges": [...]}}
  }
}
```

**Синхронизация с PostgreSQL:**
```
Product Service (PostgreSQL)
  ↓ (product.created event → Kafka)
Search Service
  ↓ (consume event)
Elasticsearch (index document)
```

### 3.4 ClickHouse 23+

**Колоночная OLAP БД для аналитики и метрик.**

**Почему ClickHouse?**

✅ **Скорость аналитики** - колоночное хранение
✅ **Сжатие** - 10-100x меньше места чем PostgreSQL
✅ **Масштабируемость** - миллиарды строк
✅ **Real-time** - запросы по свежим данным

**Применение:**

**Analytics Service пишет:**
- Просмотры товаров (product views)
- Клики (click events)
- Конверсии (conversions)
- Продажи (sales)
- Метрики производительности

**Пример таблицы:**
```sql
CREATE TABLE events (
    event_id UUID,
    event_type String,
    user_id UInt64,
    product_id UInt64,
    timestamp DateTime,
    session_id String,
    device_type String
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (event_type, timestamp);
```

### 3.5 MinIO / S3

**Object storage для файлов (изображения, документы).**

**Хранится:**
- Изображения товаров
- Аватары пользователей
- Документы (чеки, накладные)
- Логи (архивы)

**Структура:**
```
Bucket: product-images
  /products/{product_id}/main.jpg
  /products/{product_id}/thumbnail.jpg
  /products/{product_id}/gallery/1.jpg

Bucket: user-avatars
  /users/{user_id}/avatar.jpg
```

---

## 4. Обмен сообщениями

### 4.1 Apache Kafka 3.6+

**Распределённый event streaming platform.**

**Почему Kafka?**

✅ **Высокая throughput** - миллионы сообщений/секунду
✅ **Персистентность** - события сохраняются на диске
✅ **Replay** - можно воспроизвести события заново
✅ **Масштабируемость** - partitions для параллелизма
✅ **Гарантии доставки** - at-least-once, exactly-once

**Топики в проекте:**

| Топик | Продюсер | Консюмеры | Retention |
|-------|----------|-----------|-----------|
| `user.created` | User Service | Analytics, Notification | 7 дней |
| `user.updated` | User Service | Analytics | 7 дней |
| `product.created` | Product Service | Search, Analytics | 30 дней |
| `product.updated` | Product Service | Search, Analytics | 30 дней |
| `product.stock_changed` | Warehouse Service | Product Service | 7 дней |
| `order.created` | Order Service | Payment, Warehouse, Notification | 30 дней |
| `order.confirmed` | Order Service | Delivery, Analytics | 30 дней |
| `order.cancelled` | Order Service | Payment (refund), Analytics | 30 дней |
| `payment.completed` | Payment Service | Order, Analytics | 30 дней |
| `payment.failed` | Payment Service | Order, Notification | 30 дней |
| `delivery.shipped` | Delivery Service | Order, Notification | 30 дней |
| `delivery.delivered` | Delivery Service | Order, Notification | 30 дней |

**Партиционирование:**
- Partition key = `user_id` (для user events)
- Partition key = `order_id` (для order events)

**Гарантии:**
- **Producer**: `acks=all` (все реплики подтвердили)
- **Consumer**: manual commit после обработки

---

## 5. Observability

### 5.1 OpenTelemetry

**Единый стандарт для трейсинга, метрик, логов.**

**Почему OpenTelemetry?**

✅ **Vendor-neutral** - не привязка к конкретному вендору
✅ **Auto-instrumentation** - автоматическое добавление трейсинга
✅ **Корреляция** - связь traces, metrics, logs через trace_id

**Инструментация Go приложений:**
```go
import "go.opentelemetry.io/otel"

// Создание span
ctx, span := tracer.Start(ctx, "processOrder")
defer span.End()

// Добавление атрибутов
span.SetAttributes(
    attribute.String("order.id", orderID),
    attribute.Float64("order.total", total),
)
```

### 5.2 Jaeger

**Distributed tracing system.**

**Применение:**
- Трейсинг запросов через все микросервисы
- Анализ латентности
- Поиск узких мест
- Debugging распределённых транзакций

**Пример trace:**
```
HTTP Request → API Gateway (50ms)
  ├─ gRPC Call → User Service (10ms)
  │   └─ DB Query → PostgreSQL (5ms)
  └─ gRPC Call → Order Service (200ms)
      ├─ DB Query → PostgreSQL (20ms)
      ├─ Kafka Publish → order.created (5ms)
      └─ gRPC Call → Product Service (150ms)
          └─ Redis Get → Cache (2ms)
```

### 5.3 Prometheus + Grafana

**Мониторинг метрик и визуализация.**

**Метрики (примеры):**

```
# Request rate
http_requests_total{service="order-service", method="POST", endpoint="/orders"}

# Latency
http_request_duration_seconds{service="order-service", quantile="0.99"}

# Error rate
http_requests_failed_total{service="order-service"}

# Business metrics
orders_created_total
orders_revenue_total
payment_success_rate
```

**Grafana Dashboards:**
- Service overview (RPS, latency, errors)
- Business metrics (orders, revenue)
- Infrastructure (CPU, memory, disk)
- Kafka (lag, throughput)

### 5.4 Loki

**Централизованное хранение логов (как Prometheus для логов).**

**Структурированные логи (JSON):**
```json
{
  "timestamp": "2025-12-22T10:00:00Z",
  "level": "info",
  "service": "order-service",
  "trace_id": "abc123",
  "span_id": "def456",
  "message": "Order created",
  "order_id": "order-789",
  "user_id": "user-123"
}
```

**Поиск логов:**
```
{service="order-service"} |= "error" | json | order_id="order-789"
```

---

## 6. Инфраструктура

### 6.1 Docker

**Контейнеризация всех сервисов.**

**Dockerfile пример:**
```dockerfile
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /app/bin/service ./cmd/service

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bin/service .
EXPOSE 8080 9090
CMD ["./service"]
```

### 6.2 Kubernetes

**Оркестрация контейнеров.**

**Деплоймент каждого сервиса:**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: order-service
spec:
  replicas: 3
  template:
    spec:
      containers:
      - name: order-service
        image: order-service:v1.0
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
```

**Фичи K8s:**
- **Auto-scaling** (HPA) - по CPU/memory
- **Health checks** - liveness, readiness probes
- **Service discovery** - через DNS
- **Load balancing** - встроенный L4 балансировщик
- **Rolling updates** - zero-downtime deployments

### 6.3 Terraform

**Infrastructure as Code.**

**Управление:**
- Kubernetes clusters
- Databases (PostgreSQL RDS, Redis ElastiCache)
- Storage (S3 buckets)
- Networking (VPC, subnets, security groups)

---

## Выводы

### Почему именно этот стек?

| Требование | Решение | Обоснование |
|------------|---------|-------------|
| **Высокая производительность** | Go + gRPC | Компиляция, легковесные goroutines |
| **Масштабируемость** | Stateless services + Kubernetes | Горизонтальное масштабирование |
| **Event-driven** | Apache Kafka | Async communication, replay events |
| **Быстрый поиск** | Elasticsearch | Inverted index, sub-second search |
| **Аналитика** | ClickHouse | Колоночное хранение, OLAP |
| **Observability** | OpenTelemetry + Jaeger + Prometheus | Full visibility |
| **Developer Experience** | Go simplicity + Code generation | Быстрое onboarding новичков |

---

**Версия**: 1.0
**Дата**: 2025-12-22
**Статус**: Draft
