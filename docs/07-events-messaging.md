# 07 - События и Kafka

## Топики Kafka

### user.created
```json
{
  "event_id": "uuid",
  "event_type": "user.created",
  "timestamp": "2025-12-22T10:00:00Z",
  "data": {
    "user_id": "uuid",
    "email": "user@example.com",
    "role": "buyer"
  }
}
```

### order.created
```json
{
  "event_id": "uuid",
  "event_type": "order.created",
  "timestamp": "2025-12-22T10:00:00Z",
  "data": {
    "order_id": "uuid",
    "user_id": "uuid",
    "total": 100.50,
    "items": [...]
  }
}
```

### payment.completed
```json
{
  "event_id": "uuid",
  "event_type": "payment.completed",
  "timestamp": "2025-12-22T10:01:00Z",
  "data": {
    "payment_id": "uuid",
    "order_id": "uuid",
    "amount": 100.50,
    "payment_method": "credit_card"
  }
}
```

## Подписчики

| Топик | Консюмеры |
|-------|-----------|
| user.created | Analytics Service |
| order.created | Payment Service, Notification Service |
| payment.completed | Order Service, Notification Service |
| delivery.shipped | Order Service, Notification Service |

---

**Версия**: 1.0
**Дата**: 2025-12-22
