# 03 - Обзор микросервисов

## Содержание
- [1. Карта микросервисов](#1-карта-микросервисов)
- [2. MVP Сервисы (Фаза 1)](#2-mvp-сервисы-фаза-1)
- [3. Будущие сервисы (Фаза 2+)](#3-будущие-сервисы-фаза-2)
- [4. Взаимодействие сервисов](#4-взаимодействие-сервисов)

---

## 1. Карта микросервисов

### 1.1 Полная карта (12+ сервисов)

```
                    ┌─────────────────┐
                    │   API Gateway   │
                    └────────┬────────┘
                             │
        ┌────────────────────┼────────────────────┐
        │                    │                    │
  ┌─────▼─────┐      ┌──────▼──────┐     ┌──────▼──────┐
  │   CORE    │      │   SUPPORT   │     │INFRASTRUCTURE│
  │ SERVICES  │      │  SERVICES   │     │  SERVICES   │
  └───────────┘      └─────────────┘     └─────────────┘
        │                    │                    │
  • User Service      • Search Service    • Notification
  • Product Catalog   • Recommendation    • Analytics
  • Cart Service      • Review Service    • Fraud Detection
  • Order Service     • Warehouse Service
  • Payment Service
  • Delivery Service
```

### 1.2 Категории сервисов

| Категория | Сервисы | Описание |
|-----------|---------|----------|
| **Core (MVP)** | User, Product, Cart, Order, Payment, Delivery | Основной функционал e-commerce |
| **Support** | Search, Warehouse, Recommendation, Review | Дополнительные возможности |
| **Infrastructure** | Notification, Analytics, Fraud Detection | Вспомогательные сервисы |
| **Gateway** | API Gateway | Единая точка входа |

---

## 2. MVP Сервисы (Фаза 1)

### 2.1 User Service

**Ответственность:** Управление пользователями и аутентификация

**Основные возможности:**
- Регистрация пользователей (покупатели, продавцы)
- Аутентификация (email/password)
- Управление профилем
- Ролевая модель (RBAC)
- Генерация JWT токенов

**API (gRPC methods):**
- `CreateUser` - регистрация
- `GetUser` - получение пользователя по ID
- `UpdateUser` - обновление профиля
- `DeleteUser` - удаление пользователя
- `Authenticate` - вход в систему
- `ValidateToken` - проверка JWT токена

**База данных:**
- PostgreSQL
- Таблицы: `users`, `roles`, `user_roles`, `sessions`

**Публикуемые события:**
- `user.created`
- `user.updated`
- `user.deleted`
- `user.logged_in`

**Зависимости:** Нет (standalone сервис)

---

### 2.2 Product Catalog Service

**Ответственность:** Управление каталогом товаров

**Основные возможности:**
- CRUD операции с товарами
- Управление категориями (древовидная структура)
- Управление атрибутами товаров (цвет, размер, и т.д.)
- Управление ценами и скидками
- Загрузка изображений

**API (gRPC methods):**
- `CreateProduct` - создание товара
- `GetProduct` - получение товара
- `UpdateProduct` - обновление товара
- `DeleteProduct` - удаление товара
- `ListProducts` - список товаров с фильтрацией
- `GetCategories` - получение категорий
- `CheckAvailability` - проверка наличия товара

**База данных:**
- PostgreSQL
- Таблицы: `products`, `categories`, `product_images`, `product_attributes`, `prices`

**Публикуемые события:**
- `product.created`
- `product.updated`
- `product.deleted`
- `product.price_changed`

**Зависимости:** 
- MinIO/S3 для хранения изображений

---

### 2.3 Cart Service

**Ответственность:** Управление корзинами покупателей

**Основные возможности:**
- Добавление/удаление товаров в корзину
- Изменение количества
- Расчёт итоговой стоимости
- Сохранение корзины между сессиями
- Автоочистка старых корзин (TTL)

**API (gRPC methods):**
- `AddItem` - добавить товар
- `RemoveItem` - удалить товар
- `UpdateQuantity` - изменить количество
- `GetCart` - получить корзину
- `ClearCart` - очистить корзину
- `CalculateTotal` - расчёт суммы

**База данных:**
- Redis (primary) - быстрый доступ, TTL 24 часа
- PostgreSQL (backup) - персистентность

**Публикуемые события:**
- `cart.item_added`
- `cart.item_removed`
- `cart.cleared`

**Зависимости:**
- Product Catalog Service (проверка цены и наличия)

---

### 2.4 Order Service

**Ответственность:** Обработка заказов

**Основные возможности:**
- Создание заказа из корзины
- Управление жизненным циклом заказа (state machine)
- История заказов
- Отмена заказа
- Расчёт стоимости доставки

**Жизненный цикл заказа:**
```
CREATED → PAYMENT_PENDING → PAID → WAREHOUSE_RESERVED →
SHIPPED → IN_DELIVERY → DELIVERED → COMPLETED

Альтернативы:
PAYMENT_FAILED → CANCELLED
PAYMENT_PENDING → CANCELLED (по запросу пользователя)
DELIVERED → RETURN_REQUESTED → RETURNED
```

**API (gRPC methods):**
- `CreateOrder` - создание заказа
- `GetOrder` - получение заказа
- `UpdateOrderStatus` - обновление статуса
- `CancelOrder` - отмена заказа
- `ListUserOrders` - история заказов пользователя

**База данных:**
- PostgreSQL
- Таблицы: `orders`, `order_items`, `order_history`

**Публикуемые события:**
- `order.created`
- `order.confirmed`
- `order.cancelled`
- `order.shipped`
- `order.delivered`

**Зависимости:**
- User Service (проверка пользователя)
- Product Catalog (проверка товаров)
- Cart Service (получение корзины)

---

### 2.5 Payment Service

**Ответственность:** Обработка платежей

**Основные возможности:**
- Интеграция с платёжными шлюзами (mock Stripe/PayPal)
- Обработка платежей
- Возвраты (refunds)
- История транзакций

**State machine платежа:**
```
PENDING → PROCESSING → COMPLETED
                    ↘ FAILED
COMPLETED → REFUND_REQUESTED → REFUNDED
```

**API (gRPC methods):**
- `ProcessPayment` - обработать платёж
- `GetPaymentStatus` - статус платежа
- `RefundPayment` - вернуть деньги
- `ListTransactions` - история транзакций

**База данных:**
- PostgreSQL
- Таблицы: `payments`, `transactions`, `refunds`

**Публикуемые события:**
- `payment.processing`
- `payment.completed`
- `payment.failed`
- `payment.refunded`

**Зависимости:**
- Order Service (для связи с заказом)
- Mock платёжных систем (Stripe/PayPal)

---

### 2.6 Delivery Service

**Ответственность:** Управление доставками

**Основные возможности:**
- Расчёт стоимости доставки
- Создание доставки
- Отслеживание статуса
- Уведомления о доставке

**State machine доставки:**
```
CREATED → ASSIGNED_TO_COURIER → PICKED_UP →
IN_TRANSIT → OUT_FOR_DELIVERY → DELIVERED
```

**API (gRPC methods):**
- `CalculateDeliveryCost` - расчёт стоимости
- `CreateDelivery` - создание доставки
- `UpdateDeliveryStatus` - обновление статуса
- `GetDeliveryStatus` - получение статуса
- `TrackDelivery` - отслеживание

**База данных:**
- PostgreSQL
- Таблицы: `deliveries`, `delivery_addresses`, `couriers`, `delivery_history`

**Публикуемые события:**
- `delivery.created`
- `delivery.assigned`
- `delivery.picked_up`
- `delivery.in_transit`
- `delivery.delivered`

**Зависимости:**
- Order Service (связь с заказом)
- Mock служб доставки

---

### 2.7 API Gateway

**Ответственность:** Единая точка входа для клиентов

**Основные возможности:**
- Маршрутизация запросов к сервисам
- Аутентификация и авторизация
- Rate limiting
- Трансляция REST → gRPC
- Response aggregation (композиция ответов)
- Request/Response transformation

**Маршрутизация:**
```
POST /api/v1/users        → User Service (CreateUser)
GET  /api/v1/products     → Product Service (ListProducts)
POST /api/v1/cart/items   → Cart Service (AddItem)
POST /api/v1/orders       → Order Service (CreateOrder)
POST /api/v1/payments     → Payment Service (ProcessPayment)
```

**Rate Limiting:**
- По user_id: 1000 req/min
- По IP: 5000 req/min
- По API key: custom limits

**Технологии:**
- Kong Gateway (опция 1)
- Custom Go gateway (опция 2) - больше контроля

---

## 3. Будущие сервисы (Фаза 2+)

### 3.1 Search Service

**Ответственность:** Полнотекстовый поиск товаров

**Технологии:** Elasticsearch

**Возможности:**
- Полнотекстовый поиск по названию и описанию
- Фасетная фильтрация (по категории, цене, бренду)
- Автокомплит (suggestions)
- Персонализированный поиск

---

### 3.2 Recommendation Service

**Ответственность:** Персональные рекомендации

**Алгоритмы:**
- Collaborative filtering
- Content-based recommendations
- "Похожие товары"
- "Часто покупают вместе"

---

### 3.3 Review Service

**Ответственность:** Отзывы и рейтинги

**Возможности:**
- Создание отзывов с рейтингом (1-5 звёзд)
- Модерация отзывов
- Фото/видео в отзывах
- Ответы продавцов

---

### 3.4 Warehouse Service

**Ответственность:** Управление складами

**Возможности:**
- Управление остатками
- Резервирование товаров
- Пополнение складов
- Оптимизация размещения

---

### 3.5 Notification Service

**Ответственность:** Уведомления пользователей

**Каналы:**
- Email (SendGrid/Mailgun)
- SMS (Twilio)
- Push notifications
- In-app notifications

---

### 3.6 Analytics Service

**Ответственность:** Аналитика и отчётность

**Технологии:** ClickHouse

**Метрики:**
- Продажи по периодам
- Топ товаров
- Conversion funnel
- Cohort analysis

---

### 3.7 Fraud Detection Service

**Ответственность:** Обнаружение мошенничества

**Анализ:**
- Подозрительные транзакции
- Аномальное поведение
- Blacklist/Whitelist
- ML модели для детекции

---

## 4. Взаимодействие сервисов

### 4.1 Сценарий: Создание заказа

```
1. Client → API Gateway: POST /api/v1/orders
2. API Gateway → validates JWT token
3. API Gateway → Order Service (gRPC): CreateOrder
4. Order Service → User Service (gRPC): GetUser (проверка существования)
5. Order Service → Cart Service (gRPC): GetCart
6. Order Service → Product Service (gRPC): CheckAvailability
7. Order Service → creates order in DB (status=PENDING)
8. Order Service → Kafka: publish "order.created" event
9. Payment Service ← Kafka: consume "order.created"
10. Payment Service → processes payment
11. Payment Service → Kafka: publish "payment.completed"
12. Order Service ← Kafka: consume "payment.completed"
13. Order Service → updates order status (PAID)
14. Warehouse Service ← Kafka: consume "payment.completed"
15. Warehouse Service → reserves stock
16. Warehouse Service → Kafka: publish "stock.reserved"
17. Delivery Service ← Kafka: consume "stock.reserved"
18. Delivery Service → creates delivery
19. Delivery Service → Kafka: publish "delivery.created"
20. Notification Service ← Kafka: consume multiple events
21. Notification Service → sends email to user
```

### 4.2 Синхронная vs Асинхронная коммуникация

**Синхронная (gRPC):**
- Когда нужен немедленный ответ
- Примеры: GetUser, GetProduct, CheckAvailability
- Требует, чтобы сервис был доступен

**Асинхронная (Kafka):**
- Когда можно обработать позже
- Примеры: отправка email, обновление аналитики
- Более resilient (сервис может быть временно недоступен)

---

**Версия**: 1.0
**Дата**: 2025-12-22
**Статус**: Draft
