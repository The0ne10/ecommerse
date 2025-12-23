# E-commerce Marketplace - Техническая Документация

> **Проект**: Высоконагруженная платформа электронной коммерции (аналог Ozon/Wildberries)
> **Архитектура**: Микросервисная (12+ сервисов)
> **Tech Stack**: Go, gRPC, Apache Kafka, PostgreSQL, Redis, Elasticsearch, ClickHouse
> **Целевая нагрузка**: 100k+ товаров, 10k+ TPS обработки заказов

---

## Навигация по документации

### 📋 Основные документы

| Документ | Описание | Статус |
|----------|----------|--------|
| [00-overview.md](./00-overview.md) | Обзор проекта, бизнес-контекст, цели и метрики | ✅ Core |
| [01-architecture.md](./01-architecture.md) | Архитектурные принципы, паттерны (DDD, Event-Driven, SAGA, CQRS) | ✅ Core |
| [02-tech-stack.md](./02-tech-stack.md) | Технологический стек и обоснование выбора технологий | ✅ Core |
| [03-services-overview.md](./03-services-overview.md) | Обзор всех микросервисов и их взаимодействие | ✅ Core |

### 🎯 MVP Сервисы (Фаза 1)

| Документ | Описание | Приоритет |
|----------|----------|-----------|
| [04-core-services.md](./04-core-services.md) | **User Service, Product Catalog, Cart Service, Order Service** | 🔥 High |
| [05-payment-delivery.md](./05-payment-delivery.md) | **Payment Service, Delivery Service** | 🔥 High |

### 📊 Данные и интеграция

| Документ | Описание | Статус |
|----------|----------|--------|
| [06-data-models.md](./06-data-models.md) | Доменные модели, схемы БД, стратегии хранения данных | ✅ Core |
| [07-events-messaging.md](./07-events-messaging.md) | Kafka топики, события, асинхронная коммуникация | ✅ Core |

### 🔍 Observability & Operations

| Документ | Описание | Статус |
|----------|----------|--------|
| [08-observability.md](./08-observability.md) | Мониторинг, логирование, трейсинг (OpenTelemetry, Prometheus, Grafana) | ✅ Core |

### 🎓 Менторские материалы

| Документ | Описание | Для кого |
|----------|----------|----------|
| [99-mentor-notes.md](./99-mentor-notes.md) | Roadmap обучения, план изучения, важные концепции для новичков | 👨‍🎓 Студент |

---

## Структура микросервисов

### MVP (Фаза 1) - Core E-commerce

```
┌─────────────────┐
│   API Gateway   │ ← Единая точка входа
└────────┬────────┘
         │
    ┌────┴────────────────────────────────┐
    │                                     │
┌───▼────┐  ┌──────────┐  ┌──────┐  ┌────▼───┐
│  User  │  │ Product  │  │ Cart │  │ Order  │
│Service │  │ Catalog  │  │Service│  │Service │
└────────┘  └──────────┘  └──────┘  └───┬────┘
                                        │
                          ┌─────────────┴─────────────┐
                          │                           │
                     ┌────▼────┐              ┌───────▼──┐
                     │ Payment │              │ Delivery │
                     │ Service │              │ Service  │
                     └─────────┘              └──────────┘
```

### Будущие сервисы (Фаза 2+)

- **Search Service** - Полнотекстовый поиск на Elasticsearch (100k+ товаров)
- **Recommendation Service** - Персонализированные рекомендации
- **Review Service** - Отзывы и рейтинги товаров
- **Warehouse Service** - Управление складами и остатками
- **Notification Service** - Email, SMS, Push уведомления
- **Analytics Service** - ClickHouse для аналитики и отчётности
- **Fraud Detection Service** - Обнаружение мошенничества

---

## Ключевые технологии

| Компонент | Технология | Назначение |
|-----------|-----------|------------|
| **Backend** | Go 1.25 | Основной язык разработки |
| **Sync API** | gRPC + HTTP/REST | Синхронное взаимодействие |
| **Async Messaging** | Apache Kafka | Event-driven архитектура |
| **Database** | PostgreSQL 15+ | Основное хранилище данных |
| **Cache** | Redis 7+ | Кеширование, сессии, rate limiting |
| **Search** | Elasticsearch 8+ | Полнотекстовый поиск товаров |
| **Analytics** | ClickHouse | OLAP, аналитика, метрики |
| **Tracing** | Jaeger + OpenTelemetry | Distributed tracing |
| **Metrics** | Prometheus + Grafana | Мониторинг и алертинг |
| **Logging** | Loki | Централизованное логирование |
| **Container** | Docker + Kubernetes | Контейнеризация и оркестрация |

---

## Архитектурные паттерны

- **Domain-Driven Design (DDD)** - Разделение на bounded contexts
- **Event-Driven Architecture** - Асинхронная коммуникация через события
- **SAGA Pattern** - Распределённые транзакции
- **CQRS** - Разделение команд и запросов
- **Event Sourcing** - Хранение истории изменений
- **CDC (Change Data Capture)** - Синхронизация данных между сервисами
- **Circuit Breaker** - Защита от каскадных сбоев
- **API Gateway Pattern** - Единая точка входа
- **Database per Service** - Изолированные БД для каждого сервиса

---

## Целевые метрики производительности

| Метрика | Целевое значение | Измерение |
|---------|------------------|-----------|
| **Товары в каталоге** | 100,000+ | активных SKU |
| **Заказы (TPS)** | 10,000+ | транзакций/сек (пиковая нагрузка) |
| **Latency (p99)** | < 100ms | для read операций |
| **Latency (p99)** | < 500ms | для write операций |
| **Доступность** | 99.9% | uptime (SLA) |
| **Поиск товаров** | < 50ms | на запрос (p95) |

---

## Фазы разработки

### ✅ Фаза 0: Подготовка (текущая)
- [x] Создание технического задания
- [ ] Настройка инфраструктуры разработки
- [ ] Выбор и настройка CI/CD

### 🔄 Фаза 1: MVP (4-6 месяцев)
- [ ] User Service
- [ ] Product Catalog Service
- [ ] Cart Service
- [ ] Order Service
- [ ] Payment Service
- [ ] Delivery Service
- [ ] API Gateway
- [ ] Базовая observability

### 📅 Фаза 2: Масштабирование (3-4 месяца)
- [ ] Search Service
- [ ] Recommendation Service
- [ ] Review Service
- [ ] Warehouse Service
- [ ] Notification Service

### 📅 Фаза 3: Оптимизация (2-3 месяца)
- [ ] Analytics Service
- [ ] Fraud Detection Service
- [ ] Продвинутая observability
- [ ] Performance tuning
- [ ] Load testing

---

## Как использовать эту документацию

### Для новичков (Junior разработчики)

1. **Начните с обзора**: Прочитайте [00-overview.md](./00-overview.md) для понимания общей картины
2. **Изучите архитектуру**: [01-architecture.md](./01-architecture.md) объяснит ключевые концепции
3. **Посмотрите на технологии**: [02-tech-stack.md](./02-tech-stack.md) расскажет, почему выбраны эти инструменты
4. **Следуйте roadmap**: [99-mentor-notes.md](./99-mentor-notes.md) содержит план обучения

### Для ментора

Используйте [99-mentor-notes.md](./99-mentor-notes.md) для:
- Планирования обучающих сессий
- Отслеживания прогресса студента
- Определения следующих задач

### Для архитекторов

Фокус на:
- [01-architecture.md](./01-architecture.md) - архитектурные решения
- [03-services-overview.md](./03-services-overview.md) - взаимодействие сервисов
- [07-events-messaging.md](./07-events-messaging.md) - event-driven дизайн

---

## Контакты и поддержка

- **Вопросы по проекту**: Создайте issue в репозитории
- **Предложения**: Pull requests приветствуются
- **Менторство**: Обращайтесь к вашему ментору с вопросами

---

**Версия документации**: 1.0
**Последнее обновление**: 2025-12-22
**Автор**: Команда E-commerce Marketplace
