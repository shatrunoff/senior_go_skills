# Apache Kafka

## Что такое Kafka

Распределённая платформа для event streaming. Log-based: сообщения хранятся, можно перечитать.

## Архитектура

```
┌─────────────────────────────────────────────────────────┐
│                      Kafka Cluster                      │
│  ┌─────────┐    ┌─────────┐    ┌─────────┐             │
│  │ Broker 1│    │ Broker 2│    │ Broker 3│             │
│  │         │    │         │    │         │             │
│  │ P0(L)   │    │ P0(F)   │    │ P1(L)   │             │
│  │ P1(F)   │    │ P2(L)   │    │ P2(F)   │             │
│  └─────────┘    └─────────┘    └─────────┘             │
│                                                         │
│  ┌─────────────────────────────────────────────────┐   │
│  │                   ZooKeeper / KRaft              │   │
│  └─────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘

P = Partition, L = Leader, F = Follower
```

### Компоненты

**Broker** — сервер Kafka, хранит данные.

**Topic** — категория/канал сообщений. Логическое разделение.

**Partition** — физическое разделение topic. Append-only log. Единица параллелизма.

**Offset** — позиция сообщения в партиции. Уникальный ID внутри партиции.

**Replication** — копии партиций на разных брокерах. Leader обрабатывает запросы, followers реплицируют.

**Consumer Group** — группа consumers, совместно читающих topic.

## Партиции

### Зачем партиции
- Параллелизм (consumers читают разные партиции)
- Масштабирование (распределение по брокерам)
- Ordering гарантии (внутри партиции)

### Выбор partition
Producer выбирает партицию:
1. Явно указана
2. По ключу (hash(key) % num_partitions)
3. Round-robin (без ключа)

### Сколько партиций
- Больше партиций = больше параллелизм
- Но: больше файлов, память, время rebalance
- Правило: partitions >= max expected consumers
- Начни с малого, увеличивай по необходимости

## Consumer Groups

```
Topic: orders (3 partitions)

Consumer Group A:          Consumer Group B:
┌─────────────────┐        ┌─────────────────┐
│ Consumer A1: P0 │        │ Consumer B1: P0 │
│ Consumer A2: P1 │        │                 P1│
│ Consumer A3: P2 │        │                 P2│
└─────────────────┘        └─────────────────┘
```

- Каждая партиция — один consumer в группе
- Разные группы читают независимо
- Rebalance при добавлении/удалении consumers

## Offset Management

### Auto Commit
```
enable.auto.commit=true
auto.commit.interval.ms=5000
```
- Простой
- Риск потери (commit до обработки) или дублей (crash до commit)

### Manual Commit
- `commitSync()` — блокирующий, надёжный
- `commitAsync()` — неблокирующий, может потерять

### Стратегии
- **At-most-once:** commit перед обработкой
- **At-least-once:** commit после обработки
- **Exactly-once:** transactions + idempotent producer

## Гарантии

### Producer
- `acks=0` — fire and forget
- `acks=1` — leader подтвердил
- `acks=all` — все ISR подтвердили

### Idempotent Producer
```
enable.idempotence=true
```
Гарантирует exactly-once на уровне producer (дедупликация по sequence number).

### Transactions
Атомарная запись в несколько партиций/topics.

## Retention

Как долго хранить сообщения:
- `retention.ms` — по времени (default 7 дней)
- `retention.bytes` — по размеру
- Compacted topics — хранить последнее значение по ключу

## Типовые вопросы

### Q: Как Kafka обеспечивает высокую производительность?
**A:** 
1. Sequential I/O (append-only log)
2. Zero-copy (sendfile syscall)
3. Batching (producer и consumer)
4. Compression
5. Page cache OS
6. Партиционирование для параллелизма

### Q: Что такое ISR (In-Sync Replicas)?
**A:** Реплики, синхронизированные с leader. Сообщение считается committed когда записано во все ISR. Если replica отстаёт — исключается из ISR. `min.insync.replicas` — минимум для записи.

### Q: Как выбрать ключ партиционирования?
**A:** По бизнес-сущности, для которой важен порядок. Примеры: user_id (все события пользователя упорядочены), order_id. Избегай hot partitions (один ключ = много сообщений).

### Q: Что происходит при rebalance?
**A:** Перераспределение партиций между consumers. Триггеры: добавление/удаление consumer, crash, новые партиции. Во время rebalance — обработка останавливается. Минимизируй: sticky assignor, static membership.

### Q: Как обрабатывать consumer lag?
**A:** Мониторить lag (Burrow, Kafka metrics). Причины: медленная обработка, недостаточно consumers. Решения: оптимизировать обработку, добавить consumers (до числа партиций), увеличить партиции.

### Q: Разница между Kafka и RabbitMQ?
**A:** Kafka: log-based, хранит сообщения, replay возможен, высокий throughput, порядок per partition. RabbitMQ: queue-based, сообщение удаляется после ack, низкая latency, гибкий routing. Kafka для event streaming, RabbitMQ для task queues.

### Q: Когда использовать compacted topics?
**A:** Когда важно последнее состояние по ключу, не история. Примеры: changelog (CDC), конфигурация, кэш. Kafka хранит только последнее сообщение для каждого ключа.

### Q: Как обеспечить exactly-once?
**A:** Idempotent producer (дедупликация) + transactions (атомарность) + consumer idempotency. Или: at-least-once + идемпотентная обработка (проще, рекомендуется).

## Плюсы и минусы

### ✅ Плюсы
- Высокий throughput (миллионы msg/sec)
- Durability (репликация, persistence)
- Replay (перечитать с любого offset)
- Масштабируемость (партиции, брокеры)
- Экосистема (Connect, Streams, ksqlDB)

### ❌ Минусы
- Сложность операционная (ZooKeeper/KRaft, настройка)
- Latency выше чем RabbitMQ
- Нет гибкого routing (только по партициям)
- Порядок только внутри партиции
- Overhead для маленьких сообщений

## Когда использовать Kafka

✅ **Да:**
- Event sourcing
- Log aggregation
- Stream processing
- CDC (Change Data Capture)
- Metrics/monitoring pipelines
- Высокий throughput

❌ **Нет:**
- Простые task queues (RabbitMQ проще)
- Низкая latency критична
- Сложный routing нужен
- Маленький масштаб
