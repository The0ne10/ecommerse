# 99 - Заметки ментора и Roadmap обучения

## Содержание
- [1. Для ментора: Общий подход](#1-для-ментора-общий-подход)
- [2. Roadmap обучения студента](#2-roadmap-обучения-студента)
- [3. Фазы разработки проекта](#3-фазы-разработки-проекта)
- [4. Важные концепции для объяснения](#4-важные-концепции-для-объяснения)
- [5. Типичные ошибки новичков](#5-типичные-ошибки-новичков)
- [6. Контрольные точки (Milestones)](#6-контрольные-точки-milestones)
- [7. Рекомендуемые ресурсы](#7-рекомендуемые-ресурсы)

---

## 1. Для ментора: Общий подход

### 1.1 Философия обучения

**Принципы:**

✅ **От простого к сложному** - начинаем с монолита, затем микросервисы
✅ **Практика > Теория** - пишем код, потом объясняем концепции
✅ **Итеративность** - сначала работающий код, потом рефакторинг
✅ **Fail fast, learn fast** - не бояться ошибок, они — часть процесса
✅ **Real-world подход** - используем production-ready практики с самого начала

### 1.2 Уровни сложности

| Уровень | Студент | Что делаем |
|---------|---------|-----------|
| **L1: Beginner** | Знает основы Go, пишет простые программы | Один CRUD сервис, PostgreSQL, REST API |
| **L2: Intermediate** | Понимает HTTP, БД, может создать API | Несколько сервисов, gRPC, базовые паттерны |
| **L3: Advanced** | Разбирается в распределённых системах | Kafka, SAGA, Event Sourcing, K8s |
| **L4: Expert** | Проектирует архитектуру систем | Оптимизация, масштабирование, production |

**Ваш студент - Beginner**, поэтому начинаем с L1.

### 1.3 Временные оценки

| Фаза | Длительность | Интенсивность |
|------|--------------|---------------|
| **Фаза 0: Подготовка** | 1-2 недели | 5-10 часов/неделя |
| **Фаза 1: Первый сервис** | 2-3 недели | 10-15 часов/неделя |
| **Фаза 2: Добавление сервисов** | 4-6 недель | 15-20 часов/неделя |
| **Фаза 3: Event-driven** | 3-4 недели | 15-20 часов/неделя |
| **Фаза 4: Масштабирование** | 2-3 недели | 10-15 часов/неделя |

**Итого:** 12-18 недель (3-4.5 месяца) до работающего MVP.

---

## 2. Roadmap обучения студента

### 2.1 Фаза 0: Подготовка и основы (1-2 недели)

**Цель:** Настроить окружение и понять основы.

**Задачи студента:**

1. **Установка инструментов:**
   - [ ] Go 1.25
   - [ ] Docker и Docker Compose
   - [ ] PostgreSQL (через Docker)
   - [ ] Postman или Insomnia (для тестирования API)
   - [ ] IDE (GoLand или VSCode с Go extension)

2. **Изучение основ Go:**
   - [ ] Синтаксис: переменные, функции, структуры
   - [ ] Конкурентность: goroutines, channels
   - [ ] Работа с ошибками: error handling
   - [ ] Пакеты и модули: go mod
   - [ ] Тестирование: testing package

3. **Базовая программа "Hello World API":**
   - [ ] Создать HTTP сервер на стандартной библиотеке
   - [ ] Добавить endpoint `/health` → {"status": "ok"}
   - [ ] Добавить endpoint `/api/v1/hello` → {"message": "Hello, World"}
   - [ ] Написать unit тест

**Менторская проверка:**
- Студент может объяснить, что такое http.Handler
- Понимает разницу между sync и async операциями
- Может написать простой тест

---

### 2.2 Фаза 1: Первый микросервис - User Service (2-3 недели)

**Цель:** Создать полноценный CRUD сервис с БД.

**Шаг 1.1: Проектирование (2-3 дня)**

Задачи:
- [ ] Определить доменную модель User
- [ ] Нарисовать схему БД (таблицы users, roles)
- [ ] Спроектировать REST API endpoints
- [ ] Создать структуру проекта

**Структура проекта:**
```
user-service/
├── cmd/
│   └── server/
│       └── main.go           # Точка входа
├── internal/
│   ├── domain/              # Доменные модели
│   │   └── user.go
│   ├── repository/          # Работа с БД
│   │   └── user_repository.go
│   ├── service/             # Бизнес-логика
│   │   └── user_service.go
│   └── handler/             # HTTP handlers
│       └── user_handler.go
├── pkg/                     # Публичные библиотеки
│   └── response/
│       └── response.go
├── migrations/              # SQL миграции
│   └── 001_create_users.sql
├── config/
│   └── config.yaml
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

**Шаг 1.2: Реализация домена (2-3 дня)**

```go
// internal/domain/user.go
type User struct {
    ID        uuid.UUID  `json:"id"`
    Email     string     `json:"email"`
    Name      string     `json:"name"`
    Role      string     `json:"role"` // buyer, seller, admin
    CreatedAt time.Time  `json:"created_at"`
    UpdatedAt time.Time  `json:"updated_at"`
}

// Валидация
func (u *User) Validate() error {
    if u.Email == "" {
        return errors.New("email is required")
    }
    // ...
}
```

**Шаг 1.3: PostgreSQL и Repository (3-4 дня)**

- [ ] Написать SQL миграцию для таблицы users
- [ ] Реализовать UserRepository с методами:
  - `Create(user *User) error`
  - `GetByID(id uuid.UUID) (*User, error)`
  - `GetByEmail(email string) (*User, error)`
  - `Update(user *User) error`
  - `Delete(id uuid.UUID) error`
- [ ] Использовать библиотеку GORM или pgx

**Шаг 1.4: HTTP API (3-4 дня)**

- [ ] Создать REST endpoints:
  - `POST /api/v1/users` - создать пользователя
  - `GET /api/v1/users/:id` - получить пользователя
  - `PUT /api/v1/users/:id` - обновить пользователя
  - `DELETE /api/v1/users/:id` - удалить пользователя
  - `GET /api/v1/users` - список пользователей (с пагинацией)
- [ ] Использовать Gin или Echo фреймворк
- [ ] Добавить обработку ошибок
- [ ] Добавить валидацию входных данных

**Шаг 1.5: Тестирование (2-3 дня)**

- [ ] Unit тесты для domain (валидация)
- [ ] Integration тесты для repository (testcontainers)
- [ ] HTTP тесты для handlers (httptest package)

**Шаг 1.6: Докеризация (1-2 дня)**

- [ ] Создать Dockerfile
- [ ] docker-compose.yml с PostgreSQL
- [ ] Проверить запуск через `docker-compose up`

**Менторская проверка:**
- Сервис запускается и работает
- Все тесты проходят
- Код чистый и читаемый
- Студент может объяснить каждую часть архитектуры

**Частые вопросы студента:**

Q: **Где хранить пароли?**
A: Хешируем с помощью bcrypt, никогда не храним plain text.

Q: **Как делать пагинацию?**
A: Параметры `?page=1&limit=20`, используем OFFSET и LIMIT в SQL.

Q: **Что такое migrations и зачем они?**
A: Версионирование схемы БД, чтобы можно было откатить изменения.

---

### 2.3 Фаза 2: Добавление сервисов (4-6 недель)

**Цель:** Создать Product Catalog, Cart, Order сервисы.

**Порядок разработки:**

1. **Product Catalog Service (1.5-2 недели)**
   - Модели: Product, Category, Inventory
   - CRUD операции
   - Upload изображений в MinIO
   - Поиск товаров (простой SQL LIKE на первом этапе)

2. **Cart Service (1 неделя)**
   - Модель: Cart, CartItem
   - Redis для временного хранения
   - PostgreSQL для персистентности
   - TTL для автоочистки старых корзин

3. **Order Service (1.5-2 недели)**
   - Модель: Order, OrderItem, OrderStatus
   - State machine для статусов заказа
   - Связь с Product Service (проверка наличия)
   - Расчёт итоговой стоимости

**Новые концепции для студента:**

- **Межсервисная коммуникация:** Order Service вызывает Product Service
- **HTTP клиенты** в Go: `http.Client` с таймаутами
- **Configuration:** читаем URLs других сервисов из config
- **Error handling:** обработка ошибок от внешних сервисов

**Менторская проверка:**
- Все сервисы работают вместе
- Order Service может создать заказ, запросив данные у Product Service
- Понимание, почему важны таймауты

---

### 2.4 Фаза 3: gRPC и Event-Driven (3-4 недели)

**Цель:** Перейти на gRPC, добавить Kafka.

**Шаг 3.1: Рефакторинг на gRPC (1.5-2 недели)**

- [ ] Написать .proto файлы для User Service
- [ ] Сгенерировать Go код: `protoc --go_out=. --go-grpc_out=. user.proto`
- [ ] Заменить HTTP на gRPC в User Service
- [ ] API Gateway для трансляции REST → gRPC

**Пример .proto:**
```protobuf
syntax = "proto3";
package user.v1;

service UserService {
  rpc CreateUser(CreateUserRequest) returns (CreateUserResponse);
  rpc GetUser(GetUserRequest) returns (GetUserResponse);
}

message CreateUserRequest {
  string email = 1;
  string name = 2;
  string role = 3;
}

message CreateUserResponse {
  string id = 1;
}
```

**Шаг 3.2: Добавление Kafka (1.5-2 недели)**

- [ ] Поднять Kafka через docker-compose
- [ ] Создать Producer в Order Service (публикует `order.created`)
- [ ] Создать Consumer в Notification Service (слушает `order.created`)
- [ ] Отправка email уведомлений (mock)

**Новые концепции:**

- **Protocol Buffers:** почему binary лучше JSON
- **Event-driven architecture:** асинхронность, eventual consistency
- **Consumer groups:** параллельная обработка событий
- **At-least-once delivery:** идемпотентность обработчиков

**Менторская проверка:**
- gRPC работает между сервисами
- Kafka события доставляются
- Студент понимает разницу между sync и async коммуникацией

---

### 2.5 Фаза 4: Payment, Delivery, SAGA (3-4 недели)

**Цель:** Добавить Payment и Delivery сервисы, реализовать SAGA.

**Payment Service (1-1.5 недели):**
- Mock платёжного шлюза (эмуляция Stripe)
- State machine: PENDING → PROCESSING → COMPLETED/FAILED
- События: `payment.completed`, `payment.failed`

**Delivery Service (1-1.5 недели):**
- Расчёт стоимости доставки
- Создание доставки
- Обновление статуса: CREATED → SHIPPED → IN_TRANSIT → DELIVERED

**SAGA для создания заказа (1-1.5 недели):**

```
CreateOrder SAGA:
1. Order Service → создаёт заказ (PENDING)
   ↓ event: order.created
2. Payment Service → обрабатывает платёж
   ↓ event: payment.completed (или payment.failed)
3. Warehouse Service → резервирует товары
   ↓ event: stock.reserved (или stock.insufficient)
4. Delivery Service → создаёт доставку
   ↓ event: delivery.created
5. Order Service → обновляет статус (CONFIRMED)

Compensations (если что-то сломалось):
- payment.failed → отменить заказ
- stock.insufficient → вернуть деньги + отменить заказ
```

**Реализация:**
- Choreography-based SAGA (каждый сервис слушает события)
- Сохранение состояния SAGA в БД
- Retry logic с exponential backoff

**Менторская проверка:**
- SAGA работает от начала до конца
- Обрабатываются ошибки (compensations)
- Студент понимает, почему нужна идемпотентность

---

### 2.6 Фаза 5: Observability и Production-ready (2-3 недели)

**Цель:** Добавить мониторинг, трейсинг, логи.

**OpenTelemetry + Jaeger (1 неделя):**
- [ ] Добавить OpenTelemetry SDK во все сервисы
- [ ] Поднять Jaeger через docker-compose
- [ ] Посмотреть traces в Jaeger UI
- [ ] Найти узкое место в performance

**Prometheus + Grafana (1 неделя):**
- [ ] Экспортировать метрики из сервисов
- [ ] Создать дашборд в Grafana
- [ ] Настроить алерты (например, error rate > 5%)

**Structured Logging (2-3 дня):**
- [ ] Заменить fmt.Println на zap logger
- [ ] Добавить trace_id в каждый лог
- [ ] Настроить Loki для сбора логов

**Менторская проверка:**
- Можно отследить запрос от API Gateway до БД
- Метрики собираются и визуализируются
- Логи структурированные и доступные для поиска

---

### 2.7 Фаза 6: Kubernetes и масштабирование (2-3 недели)

**Цель:** Задеплоить в Kubernetes, настроить auto-scaling.

- [ ] Создать Kubernetes манифесты (Deployment, Service)
- [ ] Настроить Horizontal Pod Autoscaler
- [ ] Добавить health checks (liveness, readiness)
- [ ] Протестировать rolling updates
- [ ] Нагрузочное тестирование (k6 или wrk)

**Менторская проверка:**
- Сервисы деплоятся в K8s
- Auto-scaling работает
- Студент понимает, как K8s управляет контейнерами

---

## 3. Фазы разработки проекта

### Фаза 0: Подготовка (Текущая фаза)

**Статус:** ✅ Завершена (ТЗ создано)

**Что сделано:**
- [x] Создано техническое задание
- [x] Определена архитектура
- [x] Выбран технологический стек

**Что дальше:**
- [ ] Студент читает документацию
- [ ] Студент задаёт вопросы по непонятным моментам
- [ ] Студент настраивает окружение разработки

---

### Фаза 1: MVP Core Services (4-6 месяцев)

**Цель:** Работающий маркетплейс с базовыми функциями.

**Сервисы:**
1. ✅ User Service
2. ✅ Product Catalog Service
3. ✅ Cart Service
4. ✅ Order Service
5. ✅ Payment Service
6. ✅ Delivery Service
7. ✅ API Gateway

**Критерии готовности MVP:**
- [ ] Пользователь может зарегистрироваться
- [ ] Продавец может добавить товар
- [ ] Покупатель может найти товар
- [ ] Покупатель может добавить товар в корзину
- [ ] Покупатель может оформить заказ
- [ ] Система обрабатывает платёж (mock)
- [ ] Система создаёт доставку
- [ ] Покупатель получает email уведомления

---

### Фаза 2: Масштабирование (2-3 месяца)

**Сервисы:**
- Search Service (Elasticsearch)
- Warehouse Service
- Recommendation Service
- Review Service
- Notification Service (расширенная версия)

---

### Фаза 3: Оптимизация и Production (2-3 месяца)

- Analytics Service (ClickHouse)
- Fraud Detection Service
- Performance tuning
- Security hardening
- Load testing
- Disaster recovery планирование

---

## 4. Важные концепции для объяснения

### 4.1 Объясняем "Database per Service"

**Плохой пример (что НЕ делать):**
```
Order Service → напрямую читает из users_db
                (таблица User Service)
```

**Хороший пример:**
```
Order Service → gRPC call → User Service → users_db
```

**Почему это важно:**
- Изоляция данных
- Независимое развитие сервисов
- Возможность менять схему БД без влияния на других

### 4.2 Объясняем Eventual Consistency

**Сценарий:**
```
1. Order Service создаёт заказ в БД (order status = PENDING)
2. Order Service публикует event: order.created
3. Payment Service получает event через 50ms
4. Payment Service обрабатывает платёж
5. Order Service обновляет статус (status = PAID)

В промежутке 50ms: Order существует, но Payment ещё нет.
Это Eventual Consistency - в итоге данные станут консистентными.
```

**Студент должен понять:**
- В микросервисах НЕТ немедленной консистентности
- Это нормально и ожидаемо
- Система спроектирована с учётом этого

### 4.3 Объясняем Idempotency

**Проблема:**
```
Client → API: CreateOrder(orderId=123)
Network timeout ❌
Client retry → API: CreateOrder(orderId=123) снова
Результат: Два одинаковых заказа 😱
```

**Решение:**
```go
func CreateOrder(orderId string) {
    // Проверяем, существует ли заказ
    existing, _ := repo.GetByID(orderId)
    if existing != nil {
        return existing // уже создан, возвращаем его
    }

    // Создаём новый заказ
    order := &Order{ID: orderId, ...}
    repo.Create(order)
    return order
}
```

**Студент должен понять:**
- Retry - это нормально
- Операции должны быть безопасны для повтора
- Использовать уникальные ID для идемпотентности

---

## 5. Типичные ошибки новичков

### 5.1 Ошибка: "God Service"

**Проблема:**
Студент создаёт один большой сервис, который делает всё.

**Симптомы:**
```
OrderService:
- Создаёт заказ ✓
- Обрабатывает платёж ✗
- Отправляет email ✗
- Управляет складом ✗
```

**Как исправить:**
Объяснить Single Responsibility: один сервис = одна бизнес-возможность.

---

### 5.2 Ошибка: Прямой доступ к чужой БД

**Проблема:**
```go
// Order Service напрямую читает из users_db
db.Query("SELECT * FROM users_db.users WHERE id = ?", userId)
```

**Как исправить:**
Объяснить "Database per Service" и использовать gRPC вызовы.

---

### 5.3 Ошибка: Нет обработки ошибок

**Проблема:**
```go
user, _ := userService.GetUser(ctx, userId) // игнорируем ошибку
order.UserName = user.Name // паника, если user == nil
```

**Как исправить:**
```go
user, err := userService.GetUser(ctx, userId)
if err != nil {
    return fmt.Errorf("failed to get user: %w", err)
}
```

---

### 5.4 Ошибка: Нет таймаутов

**Проблема:**
```go
resp, err := http.Get("http://product-service/api/products/123")
// Если сервис не отвечает, ждём вечно
```

**Как исправить:**
```go
client := &http.Client{Timeout: 5 * time.Second}
resp, err := client.Get("...")
```

---

### 5.5 Ошибка: Хранение секретов в коде

**Проблема:**
```go
const DB_PASSWORD = "super_secret_password"
```

**Как исправить:**
```go
password := os.Getenv("DB_PASSWORD")
// или использовать config файлы с переменными окружения
```

---

## 6. Контрольные точки (Milestones)

### Milestone 1: Hello World Service ✅
- [ ] HTTP сервер запускается
- [ ] Endpoint `/health` работает
- [ ] Есть unit тест

### Milestone 2: User Service с БД ✅
- [ ] CRUD операции работают
- [ ] PostgreSQL подключена
- [ ] Есть миграции
- [ ] Сервис запускается в Docker

### Milestone 3: Несколько сервисов ✅
- [ ] User, Product, Order сервисы работают
- [ ] HTTP коммуникация между сервисами
- [ ] docker-compose запускает всё

### Milestone 4: gRPC ✅
- [ ] Рефакторинг на gRPC
- [ ] API Gateway для REST → gRPC
- [ ] Все сервисы общаются через gRPC

### Milestone 5: Event-Driven ✅
- [ ] Kafka работает
- [ ] События публикуются и потребляются
- [ ] Notification Service отправляет email

### Milestone 6: SAGA ✅
- [ ] CreateOrder SAGA работает
- [ ] Обрабатываются сбои (compensations)
- [ ] Payment и Delivery интегрированы

### Milestone 7: Observability ✅
- [ ] Трейсинг в Jaeger
- [ ] Метрики в Grafana
- [ ] Логи в Loki

### Milestone 8: Production-ready ✅
- [ ] Kubernetes deployment
- [ ] Auto-scaling работает
- [ ] Load testing выполнено

---

## 7. Рекомендуемые ресурсы

### 7.1 Книги

| Название | Автор | Для чего |
|----------|-------|----------|
| **Go Programming Language** | Donovan & Kernighan | Основы Go |
| **Building Microservices** | Sam Newman | Микросервисная архитектура |
| **Designing Data-Intensive Applications** | Martin Kleppmann | Распределённые системы |
| **Domain-Driven Design** | Eric Evans | DDD концепции |

### 7.2 Онлайн курсы

- **Go by Example** (gobyexample.com) - практические примеры Go
- **gRPC Basics** (grpc.io/docs/languages/go/basics/) - официальный туториал
- **Kafka Tutorial** (kafka.apache.org/quickstart) - быстрый старт

### 7.3 Видео

- **GopherCon talks** - конференция Go разработчиков
- **GOTO Conferences** - архитектурные темы
- **Hussein Nasser YouTube** - распределённые системы

### 7.4 Инструменты для обучения

- **Postman** - тестирование API
- **TablePlus** - GUI для PostgreSQL
- **k9s** - Kubernetes TUI
- **Grafana Loki** - просмотр логов

---

## Как использовать эти заметки

### Для ментора:

1. **Еженедельные встречи:**
   - Проверка прогресса по roadmap
   - Ответы на вопросы студента
   - Code review

2. **Перед каждой новой фазой:**
   - Объяснить концепции
   - Показать примеры
   - Дать задание

3. **После завершения фазы:**
   - Проверить код
   - Обсудить что получилось, что нет
   - Наметить следующие шаги

### Для студента:

1. **Следуй roadmap шаг за шагом**
2. **Не пропускай этапы** - каждый важен
3. **Задавай вопросы** - нет глупых вопросов
4. **Пиши код** - теория без практики бесполезна
5. **Делай коммиты часто** - маленькими порциями
6. **Документируй** - будущий ты скажет спасибо

---

## Контрольный список готовности к production

- [ ] Все сервисы имеют health checks
- [ ] Логи структурированные (JSON)
- [ ] Трейсинг настроен (trace_id везде)
- [ ] Метрики собираются
- [ ] Graceful shutdown реализован
- [ ] Ошибки обрабатываются корректно
- [ ] Секреты не в коде (используем env vars)
- [ ] Базы данных имеют индексы
- [ ] API имеет rate limiting
- [ ] Есть integration тесты
- [ ] Docker images оптимизированы (multi-stage build)
- [ ] Kubernetes манифесты с resource limits
- [ ] CI/CD pipeline настроен
- [ ] Документация API актуальна

---

**Удачи в обучении! Помните: лучший способ научиться — писать код, делать ошибки и исправлять их.**

**Версия**: 1.0
**Дата**: 2025-12-22
**Статус**: Living Document (обновляется по ходу проекта)
