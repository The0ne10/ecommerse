# 04 - Core Services (MVP)

Детальное описание основных микросервисов для MVP.

## User Service

### Доменные модели
- User: id, email, password_hash, name, role, created_at, updated_at
- Role: buyer, seller, admin

### API Endpoints (gRPC)
- CreateUser, GetUser, UpdateUser, DeleteUser, Authenticate, ValidateToken

### База данных
```
users: id (uuid), email (unique), password_hash, name, role, created_at, updated_at
sessions: id, user_id, token, expires_at
```

### Безопасность
- Пароли хешируются с bcrypt
- JWT токены с TTL 30 минут
- Refresh tokens с TTL 7 дней

---

## Product Catalog Service

### Доменные модели
- Product: id, seller_id, name, description, price, category_id, stock_quantity
- Category: id, name, parent_id (древовидная структура)

### API Endpoints (gRPC)
- CreateProduct, GetProduct, UpdateProduct, DeleteProduct, ListProducts, CheckAvailability

### База данных
```
products: id, seller_id, name, description, price, category_id, stock_quantity, created_at
categories: id, name, parent_id, level
product_images: id, product_id, url, is_main
```

### Бизнес-логика
- Только seller может создавать/редактировать свои товары
- Admin может редактировать любые товары
- Stock quantity обновляется при резервировании

---

## Cart Service

### Доменные модели
- Cart: user_id, items[], total, created_at
- CartItem: product_id, quantity, price

### API Endpoints (gRPC)
- AddItem, RemoveItem, UpdateQuantity, GetCart, ClearCart

### Хранилище
- Redis (primary): корзины с TTL 24 часа
- PostgreSQL (backup): для постоянного хранения

### Бизнес-логика
- При добавлении товара проверяется наличие на складе
- Цена берётся из Product Service в момент добавления
- Автоматическая очистка старых корзин

---

## Order Service

### Доменные модели
- Order: id, user_id, status, total, shipping_address, created_at
- OrderItem: order_id, product_id, quantity, price

### Статусы заказа
CREATED → PAYMENT_PENDING → PAID → WAREHOUSE_RESERVED → SHIPPED → IN_DELIVERY → DELIVERED → COMPLETED

### API Endpoints (gRPC)
- CreateOrder, GetOrder, UpdateOrderStatus, CancelOrder, ListUserOrders

### База данных
```
orders: id, user_id, status, total, shipping_address_id, created_at
order_items: id, order_id, product_id, quantity, price
order_history: id, order_id, from_status, to_status, changed_at, reason
```

### Бизнес-логика
- Заказ создаётся из корзины
- При создании проверяется наличие товаров
- Невозможно отменить заказ в статусе SHIPPED и выше

---

## Payment Service

### Доменные модели
- Payment: id, order_id, amount, status, payment_method, transaction_id
- Refund: id, payment_id, amount, reason, status

### Статусы платежа
PENDING → PROCESSING → COMPLETED | FAILED

### API Endpoints (gRPC)
- ProcessPayment, GetPaymentStatus, RefundPayment, ListTransactions

### База данных
```
payments: id, order_id, amount, status, payment_method, transaction_id, created_at
refunds: id, payment_id, amount, reason, status, refunded_at
```

### Интеграция
- Mock Stripe API для тестирования
- Webhook endpoints для обработки статусов
- Идемпотентность через idempotency_key

---

## Delivery Service

### Доменные модели
- Delivery: id, order_id, status, courier_id, tracking_number
- Address: id, user_id, street, city, postal_code, country

### Статусы доставки
CREATED → ASSIGNED_TO_COURIER → PICKED_UP → IN_TRANSIT → OUT_FOR_DELIVERY → DELIVERED

### API Endpoints (gRPC)
- CalculateDeliveryCost, CreateDelivery, UpdateDeliveryStatus, TrackDelivery

### База данных
```
deliveries: id, order_id, status, courier_id, tracking_number, estimated_delivery
addresses: id, user_id, street, city, postal_code, country, is_default
delivery_history: id, delivery_id, status, updated_at, location
```

### Бизнес-логика
- Стоимость рассчитывается по весу и расстоянию
- Tracking number генерируется автоматически
- Курьер назначается автоматически (round-robin)

---

**Версия**: 1.0
**Дата**: 2025-12-22
