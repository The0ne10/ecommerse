# 05 - Payment & Delivery Services

Детальное описание сервисов оплаты и доставки.

## Payment Service

### Архитектура

```
Order Service → Payment Service → Payment Gateway (Mock Stripe)
                      ↓
                 Kafka Events
                      ↓
           payment.completed / payment.failed
```

### State Machine

```
PENDING
  ↓
PROCESSING (вызов payment gateway)
  ↓
  ├─→ COMPLETED (success)
  └─→ FAILED (error)

COMPLETED
  ↓ (refund request)
REFUND_REQUESTED
  ↓
REFUNDED
```

### Payment Methods
- Credit Card (mock Stripe)
- Debit Card
- Digital Wallet (PayPal mock)
- Bank Transfer

### Идемпотентность
Используем `idempotency_key` для предотвращения дублирующих платежей:

```
Request 1: ProcessPayment(order_id=123, idempotency_key=abc)
Request 2: ProcessPayment(order_id=123, idempotency_key=abc) → returns same result
```

### Обработка ошибок
- Insufficient funds → payment.failed event
- Network timeout → retry with exponential backoff
- Gateway unavailable → circuit breaker открывается

---

## Delivery Service

### Архитектура

```
Order Service → Delivery Service → Courier API (Mock)
                      ↓
                 Kafka Events
                      ↓
   delivery.created / delivery.shipped / delivery.delivered
```

### Расчёт стоимости доставки

Формула:
```
cost = base_cost + (weight * weight_multiplier) + (distance * distance_multiplier)
```

Параметры:
- base_cost: 5 USD
- weight_multiplier: 0.1 USD/kg
- distance_multiplier: 0.05 USD/km

### Tracking System
- Генерация уникального tracking number
- История перемещения посылки
- Оценка времени доставки (ETA)

### Интеграция с курьерами
- Автоматическое назначение курьера
- API для обновления статуса
- Геолокация в реальном времени (будущая фича)

---

**Версия**: 1.0
**Дата**: 2025-12-22
