# Паттерны асинхронных систем

## Transactional Outbox

### Проблема
Нужно атомарно: сохранить в БД И отправить событие.

```
1. Save to DB     ✓
2. Send to Kafka  ✗ (crash)
→ Данные сохранены, событие потеряно
```

### Решение
Сохраняем событие в outbox таблицу в той же транзакции.

```
┌─────────────────────────────────────────┐
│              Database                    │
│  ┌─────────────┐  ┌─────────────────┐   │
│  │   orders    │  │     outbox      │   │
│  │             │  │                 │   │
│  │ id, data... │  │ id, event, sent │   │
│  └─────────────┘  └─────────────────┘   │
└─────────────────────────────────────────┘
         │                    │
         │                    │ Outbox Processor
         │                    ▼
         │              ┌──────────┐
         │              │  Kafka   │
         │              └──────────┘
```

**Шаги:**
1. BEGIN TRANSACTION
2. INSERT INTO orders
3. INSERT INTO outbox (event)
4. COMMIT

Отдельный процесс читает outbox и публикует в Kafka.

### Варианты реализации
- **Polling:** периодически читать outbox
- **CDC (Debezium):** слушать WAL/binlog

## Saga Pattern

### Проблема
Распределённая транзакция между сервисами.

### Решение
Последовательность локальных транзакций с компенсациями.

```
Order Service    Payment Service    Inventory Service
     │                  │                   │
     │──Create Order───►│                   │
     │                  │──Process Payment─►│
     │                  │                   │──Reserve Stock
     │                  │                   │
     │                  │◄──────────────────│ (failure)
     │                  │                   │
     │◄─Refund Payment──│                   │
     │                  │                   │
     │──Cancel Order────│                   │
```

### Типы Saga

**Choreography (хореография)**
Сервисы слушают события и реагируют.
- ✅ Простой, decoupled
- ❌ Сложно отследить flow, циклические зависимости

**Orchestration (оркестрация)**
Центральный координатор управляет шагами.
- ✅ Явный flow, легче отлаживать
- ❌ Single point of failure, coupling к orchestrator

### Компенсации
Каждый шаг должен иметь компенсирующее действие:
- Create Order → Cancel Order
- Process Payment → Refund Payment
- Reserve Stock → Release Stock

## Idempotency (Идемпотентность)

### Проблема
Сообщение может быть доставлено несколько раз.

### Решение
Обработка одного сообщения несколько раз даёт тот же результат.

**Способы:**
1. **Idempotency Key** — уникальный ID сообщения, проверка "уже обработано?"
2. **Естественная идемпотентность** — SET balance = 100 (не += 100)
3. **Версионирование** — обновлять только если version совпадает

```
┌─────────────────────────────────────┐
│         processed_events            │
│  ┌─────────────────────────────┐   │
│  │ event_id (PK) │ processed_at│   │
│  │ abc-123       │ 2024-01-15  │   │
│  └─────────────────────────────┘   │
└─────────────────────────────────────┘

1. Check: SELECT FROM processed_events WHERE event_id = ?
2. If exists → skip
3. Process event
4. INSERT INTO processed_events
```

## Event Sourcing

### Концепция
Храним события, а не текущее состояние.

```
Event Store:
┌────────────────────────────────────────────┐
│ OrderCreated    {id: 1, items: [...]}      │
│ ItemAdded       {order_id: 1, item: ...}   │
│ PaymentReceived {order_id: 1, amount: 100} │
│ OrderShipped    {order_id: 1}              │
└────────────────────────────────────────────┘

Current State = replay(events)
```

### Плюсы
- Полная история изменений
- Audit log из коробки
- Можно перестроить состояние
- Temporal queries

### Минусы
- Сложность
- Eventual consistency
- Event versioning
- Storage растёт

## CQRS (Command Query Responsibility Segregation)

### Концепция
Разделение моделей для записи и чтения.

```
        Commands                    Queries
           │                           │
           ▼                           ▼
    ┌─────────────┐            ┌─────────────┐
    │Write Model  │───Events──►│ Read Model  │
    │(Domain)     │            │(Projections)│
    └─────────────┘            └─────────────┘
           │                           │
           ▼                           ▼
    ┌─────────────┐            ┌─────────────┐
    │  Write DB   │            │  Read DB    │
    └─────────────┘            └─────────────┘
```

### Когда использовать
- Разная нагрузка read/write
- Сложные read модели
- Event Sourcing

## Типовые вопросы

### Q: Как реализовать exactly-once processing?
**A:** At-least-once delivery + idempotent consumer. Сохраняй processed event IDs. Проверяй перед обработкой. Используй транзакции для атомарности check + process.

### Q: Outbox vs CDC — что выбрать?
**A:** Outbox (polling): проще, не нужна инфраструктура CDC. CDC (Debezium): ниже latency, не нагружает БД polling'ом, но сложнее настроить. Для начала — outbox.

### Q: Choreography vs Orchestration saga?
**A:** Choreography: простые flows, мало шагов, сервисы независимы. Orchestration: сложные flows, нужна видимость, централизованная обработка ошибок. Часто начинают с choreography, переходят к orchestration.

### Q: Как версионировать события?
**A:** 
1. Новые поля optional (backward compatible)
2. Upcasters: трансформация старых событий при чтении
3. Новый тип события (OrderCreatedV2)
4. Schema registry (Avro, Protobuf)

### Q: Как обрабатывать failed saga?
**A:** Компенсирующие транзакции в обратном порядке. Retry с backoff для transient errors. Dead letter для permanent failures. Мониторинг и алерты на stuck sagas.

### Q: Event Sourcing vs традиционный CRUD?
**A:** ES: нужна история, audit, temporal queries, сложный домен. CRUD: простые сценарии, не нужна история, проще. ES добавляет сложность, используй когда есть явная польза.

## Лучшие практики

1. **Idempotency везде** — сообщения будут дублироваться
2. **Correlation ID** — для трассировки через систему
3. **Dead Letter Queue** — для failed messages
4. **Мониторинг lag** — consumer отстаёт?
5. **Schema evolution** — backward compatible changes
6. **Retry с backoff** — не DDoS'ь при ошибках
7. **Graceful shutdown** — дообработай in-flight messages
