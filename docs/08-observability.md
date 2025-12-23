# 08 - Observability

## Компоненты

### 1. Distributed Tracing (Jaeger)
- Трейсинг запросов через все сервисы
- Анализ latency
- Поиск bottlenecks

### 2. Metrics (Prometheus)
Ключевые метрики:
- Request rate (RPS)
- Error rate
- Latency (p50, p95, p99)
- Business metrics (orders created, revenue)

### 3. Logging (Loki)
Структурированные JSON логи:
```json
{
  "timestamp": "2025-12-22T10:00:00Z",
  "level": "info",
  "service": "order-service",
  "trace_id": "abc123",
  "message": "Order created",
  "order_id": "order-789"
}
```

### 4. Dashboards (Grafana)
- Service overview
- Business metrics
- Infrastructure metrics
- Alerts

---

**Версия**: 1.0
**Дата**: 2025-12-22
