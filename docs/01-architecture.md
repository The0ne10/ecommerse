# 01 - Архитектура E-commerce Marketplace

## Содержание
- [1. Архитектурный обзор](#1-архитектурный-обзор)
- [2. Архитектурные принципы](#2-архитектурные-принципы)
- [3. Архитектурные паттерны](#3-архитектурные-паттерны)
- [4. Коммуникация между сервисами](#4-коммуникация-между-сервисами)
- [5. Управление данными](#5-управление-данными)
- [6. Безопасность](#6-безопасность)
- [7. Масштабируемость и отказоустойчивость](#7-масштабируемость-и-отказоустойчивость)

---

## 1. Архитектурный обзор

### 1.1 Общая архитектура

E-commerce Marketplace построен на **микросервисной архитектуре** с **event-driven** подходом. Система состоит из независимых сервисов, каждый из которых отвечает за определённую бизнес-возможность.

```
┌─────────────────────────────────────────────────────────────────┐
│                        CLIENT LAYER                             │
│  Web App │ Mobile App │ Admin Panel │ Third-party Integrations  │
└────────────────────────────┬────────────────────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────────────┐
│                       API GATEWAY                               │
│  Routing │ Auth │ Rate Limiting │ Request Transformation        │
└────────────────────────────┬────────────────────────────────────┘
                             │
        ┌────────────────────┴────────────────────┐
        │                                         │
┌───────▼──────────┐                  ┌──────────▼──────────┐
│  CORE SERVICES   │                  │  SUPPORT SERVICES   │
│                  │                  │                     │
│ • User Service   │                  │ • Search Service    │
│ • Product Service│                  │ • Notification Svc  │
│ • Cart Service   │◄────────────────►│ • Analytics Service │
│ • Order Service  │                  │ • Recommendation    │
│ • Payment Service│                  │ • Review Service    │
│ • Delivery Svc   │                  │ • Warehouse Service │
└──────────────────┘                  └─────────────────────┘
        │                                         │
        └────────────────────┬────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────────────┐
│                    EVENT BUS (Apache Kafka)                     │
│  Topics: user.*, product.*, order.*, payment.*, delivery.*      │
└─────────────────────────────────────────────────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────────────┐
│                     DATA LAYER                                  │
│ PostgreSQL │ Redis │ Elasticsearch │ ClickHouse │ S3/MinIO     │
└─────────────────────────────────────────────────────────────────┘
```

### 1.2 Уровни архитектуры

| Уровень | Компоненты | Назначение |
|---------|-----------|------------|
| **Client Layer** | Web, Mobile, Admin, API clients | Взаимодействие с пользователями |
| **API Gateway** | Kong, Nginx, или Custom gateway | Единая точка входа, маршрутизация |
| **Service Layer** | Микросервисы (Go) | Бизнес-логика |
| **Messaging Layer** | Apache Kafka | Асинхронная коммуникация |
| **Data Layer** | PostgreSQL, Redis, Elasticsearch | Хранение данных |
| **Observability** | Jaeger, Prometheus, Grafana, Loki | Мониторинг и трейсинг |

---

## 2. Архитектурные принципы

### 2.1 Domain-Driven Design (DDD)

Система проектируется вокруг бизнес-доменов, а не технических компонентов.

**Bounded Contexts (ограниченные контексты):**

```
┌─────────────────────┐
│   USER CONTEXT      │
│                     │
│ Entities:           │
│ • User              │
│ • Profile           │
│ • Authentication    │
│ • Authorization     │
└─────────────────────┘

┌─────────────────────┐
│  CATALOG CONTEXT    │
│                     │
│ Entities:           │
│ • Product           │
│ • Category          │
│ • Inventory         │
│ • Pricing           │
└─────────────────────┘

┌─────────────────────┐
│  ORDER CONTEXT      │
│                     │
│ Entities:           │
│ • Order             │
│ • OrderItem         │
│ • OrderStatus       │
│ • ShippingAddress   │
└─────────────────────┘

┌─────────────────────┐
│  PAYMENT CONTEXT    │
│                     │
│ Entities:           │
│ • Payment           │
│ • Transaction       │
│ • PaymentMethod     │
│ • Refund            │
└─────────────────────┘
```

**Ключевые принципы DDD:**

- **Ubiquitous Language** - единый язык для разработчиков и бизнеса
- **Bounded Context** - чёткие границы ответственности каждого сервиса
- **Aggregates** - группы связанных объектов с одним корнем (Aggregate Root)
- **Domain Events** - события для коммуникации между контекстами

### 2.2 Single Responsibility Principle

Каждый микросервис отвечает за **одну** бизнес-возможность:

- **User Service** - ТОЛЬКО управление пользователями
- **Product Catalog** - ТОЛЬКО управление товарами
- **Order Service** - ТОЛЬКО обработка заказов

**Антипаттерн:** Не создавать "god services", которые делают всё.

### 2.3 Database per Service

Каждый сервис имеет **собственную** базу данных. Другие сервисы НЕ могут напрямую обращаться к чужой БД.

```
┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│ User Service │      │Product Service│     │ Order Service│
└──────┬───────┘      └──────┬───────┘      └──────┬───────┘
       │                     │                     │
       ▼                     ▼                     ▼
┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│   users_db   │      │ products_db  │      │  orders_db   │
│ (PostgreSQL) │      │ (PostgreSQL) │      │ (PostgreSQL) │
└──────────────┘      └──────────────┘      └──────────────┘
```

**Преимущества:**
- Изоляция данных
- Независимое масштабирование
- Свобода выбора технологии БД
- Отказоустойчивость

**Недостатки:**
- Невозможность JOIN-ов между сервисами
- Необходимость распределённых транзакций
- Дублирование данных

### 2.4 API-First Design

API проектируется **до** реализации. Используется Contract-First подход:

1. Определяется API контракт (Protocol Buffers для gRPC, OpenAPI для REST)
2. Контракт согласовывается между командами
3. Генерируются клиенты и серверы из контракта
4. Реализуется бизнес-логика

**Преимущества:**
- Параллельная разработка (frontend и backend)
- Чёткие границы между сервисами
- Автоматическая генерация кода
- Валидация запросов/ответов

### 2.5 Stateless Services

Сервисы НЕ хранят состояние сессии. Всё состояние хранится в БД или кеше (Redis).

**Stateless означает:**
- Любой инстанс сервиса может обработать любой запрос
- Нет sticky sessions
- Простое горизонтальное масштабирование
- Отказ инстанса не влияет на пользователей

**Где хранится состояние:**
- **Сессии пользователей** → Redis
- **Корзины** → Redis (с TTL) + PostgreSQL (для персистентности)
- **Заказы** → PostgreSQL
- **Locks** → Redis (distributed locks)

### 2.6 Idempotency

Все операции должны быть **идемпотентными** - безопасными для повторного выполнения.

**Пример:**
```
Запрос 1: CreateOrder(orderId="123", amount=100) → Order created
Запрос 2: CreateOrder(orderId="123", amount=100) → Order already exists (не создаётся дубликат)
```

**Реализация:**
- **Idempotency Keys** - уникальный ID для каждой операции
- **Проверка дубликатов** - перед созданием проверяем существование
- **Upsert вместо Insert** - обновление, если уже существует

**Где критично:**
- Создание заказов
- Обработка платежей
- Обновление остатков на складе

### 2.7 Fail Fast

Система должна быстро отказывать вместо долгого ожидания.

**Практики:**
- **Timeouts** - каждый запрос имеет дедлайн
- **Circuit Breakers** - остановка запросов к недоступному сервису
- **Health Checks** - проверка состояния зависимостей
- **Graceful Degradation** - работа с ограниченной функциональностью

---

## 3. Архитектурные паттерны

### 3.1 Event-Driven Architecture

Сервисы коммуницируют через **события** (events), а не прямые вызовы.

**Пример потока:**

```
1. Order Service создаёт заказ
   ↓
2. Публикует событие: "OrderCreated"
   ↓
3. Подписчики реагируют:
   • Payment Service → начинает обработку платежа
   • Warehouse Service → резервирует товары
   • Notification Service → отправляет email подтверждение
   • Analytics Service → обновляет метрики
```

**Преимущества:**
- **Loose coupling** - сервисы не знают друг о друге
- **Scalability** - легко добавить новых подписчиков
- **Resilience** - отказ одного подписчика не влияет на других
- **Audit trail** - все события сохраняются в Kafka

**Типы событий:**

| Тип | Описание | Пример |
|-----|----------|--------|
| **Domain Event** | Что-то произошло в домене | `OrderCreated`, `PaymentCompleted` |
| **Integration Event** | Синхронизация между сервисами | `ProductStockUpdated` |
| **Command Event** | Команда для выполнения | `ProcessPayment`, `ShipOrder` |

### 3.2 SAGA Pattern

Для распределённых транзакций используется **SAGA** - последовательность локальных транзакций.

**Пример: Оформление заказа**

```
SAGA: CreateOrder
├─ Step 1: Order Service → Создать заказ (PENDING)
├─ Step 2: Payment Service → Обработать платёж
│   ├─ Success → Step 3
│   └─ Failure → Compensate: Отменить заказ
├─ Step 3: Warehouse Service → Зарезервировать товары
│   ├─ Success → Step 4
│   └─ Failure → Compensate: Вернуть деньги + Отменить заказ
├─ Step 4: Delivery Service → Создать доставку
│   ├─ Success → Order CONFIRMED
│   └─ Failure → Compensate: Снять резерв + Вернуть деньги + Отменить заказ
```

**Два типа SAGA:**

1. **Choreography-based SAGA** (на событиях)
   - Нет центрального оркестратора
   - Каждый сервис слушает события и реагирует
   - Проще, но сложнее отлаживать

2. **Orchestration-based SAGA** (с оркестратором)
   - Центральный оркестратор управляет потоком
   - Явная логика компенсации
   - Легче понимать и отлаживать

**Мы используем:** Choreography для простых случаев, Orchestration для сложных.

### 3.3 CQRS (Command Query Responsibility Segregation)

Разделение **команд** (изменение состояния) и **запросов** (чтение данных).

```
┌─────────────────────────────────────────────────────┐
│                 Command Side (Write)                │
│                                                     │
│  API → Command Handler → Aggregate → Event Store   │
│                              ↓                      │
│                      Publish Event                  │
└─────────────────────────┬───────────────────────────┘
                          │
                          ▼
              ┌───────────────────────┐
              │   Event Bus (Kafka)   │
              └───────────┬───────────┘
                          │
                          ▼
┌─────────────────────────────────────────────────────┐
│                  Query Side (Read)                  │
│                                                     │
│  Event Handler → Update Read Model → Query API     │
│                                                     │
│  Read Models:                                       │
│  • PostgreSQL (structured data)                     │
│  • Elasticsearch (search)                           │
│  • Redis (cache)                                    │
└─────────────────────────────────────────────────────┘
```

**Применение в проекте:**

- **Order Service:**
  - Command: `CreateOrder`, `CancelOrder`
  - Query: `GetOrder`, `ListUserOrders`

- **Product Catalog:**
  - Command: `AddProduct`, `UpdatePrice`
  - Query: `SearchProducts`, `GetProduct`

**Преимущества:**
- Оптимизация read и write отдельно
- Масштабирование чтения и записи независимо
- Разные модели данных для чтения и записи

### 3.4 Event Sourcing

Вместо хранения текущего состояния, сохраняем **последовательность событий**.

**Традиционный подход:**
```sql
-- Хранится только текущее состояние
orders: id=123, status='SHIPPED', total=1000
```

**Event Sourcing:**
```
Event 1: OrderCreated (id=123, total=1000)
Event 2: PaymentProcessed (id=123, amount=1000)
Event 3: ItemsReserved (id=123, warehouseId=5)
Event 4: OrderShipped (id=123, trackingNumber='ABC123')
```

**Текущее состояние = replay всех событий**

**Преимущества:**
- Полная история изменений (audit log)
- Возможность воспроизвести состояние на любой момент времени
- Легко добавить новые read models (просто replay событий)
- Отладка проще (видно все события)

**Недостатки:**
- Сложность реализации
- Требуется снапшоты (snapshots) для производительности
- Нельзя просто удалить данные (GDPR проблема)

**Где используем:**
- **Order Service** - полная история заказа
- **Payment Service** - все транзакции

### 3.5 API Gateway Pattern

Единая точка входа для всех клиентов.

**Функции API Gateway:**

```
┌─────────────────────────────────────────┐
│           API GATEWAY                   │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ 1. Authentication & Authorization   │ │
│ │    • JWT validation                 │ │
│ │    • API key check                  │ │
│ └─────────────────────────────────────┘ │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ 2. Request Routing                  │ │
│ │    • /api/users → User Service      │ │
│ │    • /api/products → Product Service│ │
│ └─────────────────────────────────────┘ │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ 3. Rate Limiting                    │ │
│ │    • Per user: 1000 req/min         │ │
│ │    • Per IP: 5000 req/min           │ │
│ └─────────────────────────────────────┘ │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ 4. Request/Response Transformation  │ │
│ │    • Protocol translation           │ │
│ │    • Response aggregation           │ │
│ └─────────────────────────────────────┘ │
│                                         │
│ ┌─────────────────────────────────────┐ │
│ │ 5. Load Balancing                   │ │
│ │    • Round-robin                    │ │
│ │    • Least connections               │ │
│ └─────────────────────────────────────┘ │
└─────────────────────────────────────────┘
```

**Варианты реализации:**
- **Kong** - feature-rich, с плагинами
- **Custom Go Gateway** - полный контроль, легковесный
- **Nginx + Lua** - высокая производительность

### 3.6 Circuit Breaker Pattern

Защита от каскадных сбоев при отказе зависимых сервисов.

**Состояния Circuit Breaker:**

```
        ┌──────────┐
        │  CLOSED  │ ← Нормальная работа
        │          │   Запросы проходят
        └────┬─────┘
             │
        Failures > threshold
             │
             ▼
        ┌──────────┐
        │   OPEN   │ ← Сервис недоступен
        │          │   Запросы отклоняются сразу
        └────┬─────┘
             │
        Timeout expired
             │
             ▼
        ┌──────────┐
        │HALF-OPEN │ ← Проверка восстановления
        │          │   Пропускаем пробные запросы
        └────┬─────┘
             │
      ┌──────┴──────┐
      │             │
  Success      Failure
      │             │
      ▼             ▼
   CLOSED         OPEN
```

**Параметры:**
- **Failure threshold** - количество ошибок для открытия (например, 5)
- **Timeout** - время до проверки восстановления (например, 60 секунд)
- **Success threshold** - количество успешных запросов для закрытия (например, 2)

**Реализация в Go:** библиотека `go-resiliency/breaker` или `hystrix-go`

### 3.7 Bulkhead Pattern

Изоляция ресурсов для предотвращения каскадных сбоев.

**Аналогия:** Водонепроницаемые отсеки на корабле - если один отсек пробит, корабль не тонет.

**Применение:**

```go
// Разные пулы соединений для разных зависимостей
var (
    userDBPool     = 20 connections
    productDBPool  = 50 connections  // более критичный сервис
    analyticsPool  = 5 connections   // менее критичный
)
```

**Преимущества:**
- Медленная зависимость не блокирует всё приложение
- Критичные функции защищены от некритичных

---

## 4. Коммуникация между сервисами

### 4.1 Синхронная коммуникация (gRPC)

Используется для **запрос-ответ** взаимодействия, когда нужен немедленный результат.

**Когда использовать gRPC:**
- Получение данных (Get, List операции)
- Валидация перед созданием заказа
- Проверка остатков на складе

**Пример:**
```
Order Service → (gRPC call) → Product Service
Request: GetProduct(productId=123)
Response: Product{id=123, price=100, inStock=true}
```

**Преимущества gRPC:**
- Высокая производительность (HTTP/2, Protocol Buffers)
- Типизированные контракты
- Встроенная поддержка streaming
- Автогенерация клиентов

### 4.2 Асинхронная коммуникация (Kafka)

Используется для **событийной** коммуникации, когда не нужен немедленный ответ.

**Когда использовать Kafka:**
- Уведомления о событиях
- Синхронизация данных между сервисами
- Аналитика и логирование
- Распределённые транзакции (SAGA)

**Пример:**
```
Order Service → (publish event) → Kafka topic: order.created
Subscribers:
  • Payment Service → начинает обработку платежа
  • Notification Service → отправляет email
  • Analytics Service → обновляет метрики
```

**Преимущества Kafka:**
- Loose coupling - сервисы не знают друг о друге
- Replay событий - можно воспроизвести историю
- Высокая throughput - миллионы сообщений в секунду
- Персистентность - события хранятся (retention policy)

### 4.3 REST API для внешних клиентов

Для взаимодействия с frontend используется **REST API** (HTTP/JSON).

**API Gateway транслирует REST → gRPC:**
```
Client → REST API Gateway → gRPC → Microservice
  JSON                        Protobuf
```

---

## 5. Управление данными

### 5.1 Стратегия хранения данных

| Сервис | БД | Назначение |
|--------|-------|-----------|
| **User Service** | PostgreSQL | Транзакционные данные пользователей |
| **Product Catalog** | PostgreSQL | Каталог товаров |
| **Order Service** | PostgreSQL | Заказы и история |
| **Payment Service** | PostgreSQL | Платежи и транзакции |
| **Search Service** | Elasticsearch | Полнотекстовый поиск |
| **Cart Service** | Redis + PostgreSQL | Временные корзины + персистентность |
| **Analytics** | ClickHouse | OLAP запросы, метрики |

### 5.2 Репликация данных

Данные реплицируются между сервисами через **события**:

```
Product Service
  ↓ (product.created event)
Search Service → индексирует товар в Elasticsearch
Recommendation Service → обновляет модель рекомендаций
Analytics Service → записывает метрику в ClickHouse
```

### 5.3 Кеширование

**Многоуровневое кеширование:**

```
Level 1: Application Cache (in-memory, per instance)
  ↓ (miss)
Level 2: Distributed Cache (Redis)
  ↓ (miss)
Level 3: Database (PostgreSQL)
```

**Что кешируем:**
- Данные товаров (TTL: 5 минут)
- Сессии пользователей (TTL: 30 минут)
- Результаты поиска (TTL: 1 минута)
- Цены и остатки (TTL: 10 секунд)

**Cache Invalidation:**
- **Time-based (TTL)** - автоматическое истечение
- **Event-based** - инвалидация по событиям (product.updated)

---

## 6. Безопасность

### 6.1 Аутентификация и авторизация

**JWT-based authentication:**

```
1. User → Login (email, password)
2. User Service → validates credentials
3. User Service → generates JWT token
4. User → receives token
5. User → sends token in Authorization header
6. API Gateway → validates token
7. API Gateway → extracts user info
8. API Gateway → forwards request to service
```

**JWT содержит:**
```json
{
  "sub": "user-123",
  "email": "user@example.com",
  "role": "buyer",
  "exp": 1735000000
}
```

### 6.2 Ролевая модель (RBAC)

| Роль | Права доступа |
|------|---------------|
| **Buyer** | Просмотр товаров, создание заказов, управление корзиной |
| **Seller** | Управление своими товарами, просмотр продаж |
| **Admin** | Полный доступ ко всем ресурсам |
| **Support** | Просмотр заказов, помощь пользователям |

### 6.3 API Security

- **TLS/HTTPS** для всех внешних API
- **mTLS** для inter-service communication (опционально)
- **API Keys** для third-party интеграций
- **Rate Limiting** - защита от DDoS и злоупотреблений

---

## 7. Масштабируемость и отказоустойчивость

### 7.1 Горизонтальное масштабирование

Все сервисы stateless и могут масштабироваться добавлением инстансов:

```
Load Balancer
    ↓
┌───┴───┬───────┬───────┐
▼       ▼       ▼       ▼
Inst1  Inst2  Inst3  Inst4  ← Order Service replicas
```

**Auto-scaling на основе:**
- CPU utilization > 70%
- Memory utilization > 80%
- Request per second > threshold

### 7.2 Отказоустойчивость

**Стратегии:**

1. **Health Checks** - Kubernetes проверяет /health endpoint
2. **Graceful Shutdown** - сервис завершает текущие запросы перед остановкой
3. **Retry with Exponential Backoff** - повторы при временных сбоях
4. **Circuit Breakers** - защита от каскадных сбоев
5. **Redundancy** - минимум 2 реплики каждого сервиса

**Цель:** Отказ одного инстанса не влияет на доступность системы.

---

## Следующие шаги

После изучения архитектуры переходите к:

1. **[02-tech-stack.md](./02-tech-stack.md)** - детали технологического стека
2. **[03-services-overview.md](./03-services-overview.md)** - обзор микросервисов
3. **[04-core-services.md](./04-core-services.md)** - детальное описание core сервисов

---

**Версия**: 1.0
**Дата**: 2025-12-22
**Статус**: Draft
