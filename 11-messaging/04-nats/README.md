# NATS

## Что такое NATS

Простая, высокопроизводительная система обмена сообщениями. "Always on, dial tone for microservices."

## Варианты NATS

### Core NATS
- Pub/Sub, Request/Reply
- At-most-once delivery
- Нет persistence
- Очень быстрый, простой

### NATS JetStream
- Persistence
- At-least-once / exactly-once
- Stream processing
- Key-Value store
- Object store

## Архитектура

```
┌─────────────────────────────────────────┐
│              NATS Cluster               │
│  ┌────────┐  ┌────────┐  ┌────────┐    │
│  │ Server │──│ Server │──│ Server │    │
│  └────────┘  └────────┘  └────────┘    │
└─────────────────────────────────────────┘
       ▲              ▲              ▲
       │              │              │
   Publisher      Subscriber     Subscriber
```

- Mesh topology (все серверы связаны)
- Нет leader/follower для Core NATS
- JetStream использует Raft для consensus

## Модели коммуникации

### Publish/Subscribe
Один publisher, много subscribers.
```
Publisher ──[subject: orders.created]──► Subscriber A
                                     ──► Subscriber B
                                     ──► Subscriber C
```

### Queue Groups
Load balancing между subscribers.
```
Publisher ──[subject: tasks]──► Queue Group "workers"
                                    │
                                    ├── Worker 1 (получает часть)
                                    ├── Worker 2 (получает часть)
                                    └── Worker 3 (получает часть)
```
Каждое сообщение — один worker в группе.

### Request/Reply
Синхронный запрос-ответ.
```
Requester ──[request]──► Service
          ◄──[reply]────
```
Встроенный паттерн, не нужен отдельный reply topic.

## Subjects (Темы)

Иерархическая структура с wildcards:
```
orders.created
orders.shipped
orders.us.created
orders.eu.created
```

### Wildcards
- `*` — один токен: `orders.*` → orders.created, orders.shipped
- `>` — один или более: `orders.>` → orders.created, orders.us.created

## JetStream

### Streams
Persistent storage сообщений.
```
Stream "ORDERS"
├── Subject: orders.>
├── Retention: limits (size/age/count)
├── Storage: file/memory
└── Replicas: 3
```

### Consumers
Подписка на stream с tracking позиции.
```
Consumer "order-processor"
├── Durable: yes
├── Ack Policy: explicit
├── Deliver Policy: all/new/by_start_time
└── Max Deliver: 3 (retry limit)
```

### Delivery Policies
- `all` — все сообщения с начала
- `new` — только новые
- `by_start_sequence` — с определённого sequence
- `by_start_time` — с определённого времени

## Типовые вопросы

### Q: Разница между Core NATS и JetStream?
**A:** Core NATS: at-most-once, нет persistence, fire-and-forget, очень быстрый. JetStream: persistence, at-least-once, replay, acknowledgments. Core для real-time где потеря допустима, JetStream для надёжности.

### Q: NATS vs Kafka vs RabbitMQ?
**A:** NATS: простота, низкая latency, легковесный. Kafka: высокий throughput, долгое хранение, stream processing. RabbitMQ: гибкий routing, зрелая экосистема. NATS для микросервисов где важна простота.

### Q: Как работают Queue Groups?
**A:** Subscribers с одинаковым queue group name. Каждое сообщение доставляется одному subscriber в группе (load balancing). Разные группы получают все сообщения независимо.

### Q: Когда использовать Request/Reply?
**A:** Синхронные операции: получить данные, валидация, RPC. NATS автоматически создаёт reply subject. Таймаут на стороне requester. Проще чем реализовывать correlation в Kafka/RabbitMQ.

### Q: Как обеспечить ordering в NATS?
**A:** Core NATS: нет гарантий (разные серверы). JetStream: ordering per subject в stream. Для строгого порядка: один publisher, один consumer, или партиционирование по ключу.

### Q: Что происходит при disconnect subscriber?
**A:** Core NATS: сообщения теряются. JetStream: durable consumer сохраняет позицию, при reconnect продолжает с места остановки.

### Q: Как масштабировать NATS?
**A:** Горизонтально: добавить серверы в cluster. Queue groups для load balancing consumers. JetStream: replicas для HA. Leaf nodes для географического распределения.

## Плюсы и минусы

### ✅ Плюсы
- Очень простой (минимум конфигурации)
- Низкая latency (<1ms)
- Легковесный (один бинарник)
- Request/Reply из коробки
- Wildcards для subjects
- JetStream добавляет persistence когда нужно

### ❌ Минусы
- Core NATS: нет гарантий доставки
- Меньше экосистема чем Kafka/RabbitMQ
- JetStream моложе (меньше production опыта)
- Нет сложного routing как в RabbitMQ

## Когда использовать NATS

✅ **Да:**
- Микросервисы (service mesh communication)
- IoT (легковесный)
- Real-time где потеря допустима
- Request/Reply паттерны
- Edge computing
- Простота важнее features

❌ **Нет:**
- Нужен сложный routing (RabbitMQ лучше)
- Долгое хранение событий (Kafka лучше)
- Строгие гарантии без JetStream
- Зрелая экосистема критична

## NATS vs Альтернативы

| Сценарий | Рекомендация |
|----------|--------------|
| Простой pub/sub, low latency | NATS Core |
| Микросервисы, service mesh | NATS |
| Task queues, complex routing | RabbitMQ |
| Event sourcing, high throughput | Kafka |
| Надёжный messaging, простота | NATS JetStream |
| Stream processing | Kafka |
