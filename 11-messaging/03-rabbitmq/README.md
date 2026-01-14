# RabbitMQ

## Что такое RabbitMQ

Message broker, реализующий AMQP (Advanced Message Queuing Protocol). Queue-based: сообщение удаляется после обработки.

## Архитектура

```
Producer ──► Exchange ──► Queue ──► Consumer
                │
                │ Binding (routing key)
                ▼
            ┌───────┐
            │ Queue │
            └───────┘
```

### Компоненты

**Producer** — отправляет сообщения в exchange.

**Exchange** — роутер сообщений. Направляет в очереди по правилам.

**Queue** — буфер сообщений. FIFO.

**Binding** — связь exchange → queue с routing key.

**Consumer** — получает и обрабатывает сообщения.

## Типы Exchange

### Direct
Точное совпадение routing key.
```
Exchange ──[routing_key=order.created]──► Queue A
         ──[routing_key=order.shipped]──► Queue B
```
**Use case:** направление по типу события.

### Fanout
Broadcast во все привязанные очереди. Routing key игнорируется.
```
Exchange ──► Queue A
         ──► Queue B
         ──► Queue C
```
**Use case:** уведомления всем подписчикам.

### Topic
Pattern matching по routing key.
```
Exchange ──[order.*]──────► Queue A (order.created, order.shipped)
         ──[*.created]────► Queue B (order.created, user.created)
         ──[order.#]──────► Queue C (order.*, order.item.*)
```
- `*` — одно слово
- `#` — ноль или более слов

**Use case:** гибкая подписка по паттерну.

### Headers
Routing по заголовкам сообщения, не routing key.
**Use case:** сложные условия routing.

## Message Acknowledgment

### Auto Ack
Сообщение удаляется сразу при доставке.
- Риск потери при crash consumer
- Максимальная производительность

### Manual Ack
Consumer явно подтверждает обработку.
- `ack` — успешно обработано
- `nack` — ошибка, можно requeue
- `reject` — отклонить (в DLQ или удалить)

### Prefetch
Сколько сообщений отправить consumer до ack.
```
prefetch_count=1   — честное распределение, низкий throughput
prefetch_count=100 — высокий throughput, неравномерное распределение
```

## Durability и Persistence

### Durable Queue
Очередь переживает restart брокера.

### Persistent Message
Сообщение записывается на диск.

### Для надёжности нужно оба:
- Durable queue
- Persistent messages
- Publisher confirms

## Publisher Confirms

Подтверждение что брокер получил сообщение.
- `confirm` — сообщение принято
- `nack` — сообщение отклонено

Без confirms: fire-and-forget, возможна потеря.

## Dead Letter Exchange (DLX)

Куда направляются "мёртвые" сообщения:
- Rejected (без requeue)
- TTL истёк
- Queue length exceeded

```
Queue ──[x-dead-letter-exchange=dlx]──► DLX ──► DLQ
```

## Clustering и High Availability

### Clustering
Несколько узлов, общие метаданные.
- Очереди по умолчанию на одном узле
- Нужна репликация для HA

### Mirrored Queues (Classic)
Копии очереди на нескольких узлах.
- Master + mirrors
- При падении master — promotion

### Quorum Queues (рекомендуется)
Raft-based репликация.
- Более надёжные
- Лучше производительность
- Рекомендуются для новых систем

## Типовые вопросы

### Q: Разница между exchange типами?
**A:** Direct — точное совпадение ключа. Fanout — broadcast всем. Topic — pattern matching (* одно слово, # любое количество). Headers — по заголовкам. Выбор зависит от routing логики.

### Q: Как обеспечить надёжную доставку?
**A:** 
1. Durable queue + persistent messages
2. Publisher confirms (producer знает что доставлено)
3. Manual ack (consumer подтверждает обработку)
4. Mirrored/Quorum queues (HA)

### Q: Что такое prefetch и как выбрать значение?
**A:** Количество сообщений, отправляемых consumer до ack. Низкий (1): честное распределение, низкий throughput. Высокий (100+): высокий throughput, но один consumer может получить много. Баланс зависит от времени обработки.

### Q: Как обрабатывать poison messages?
**A:** 
1. Retry с ограничением (x-death header считает попытки)
2. После N попыток — reject без requeue
3. DLX направляет в DLQ
4. Мониторинг DLQ, ручной анализ

### Q: Quorum vs Mirrored queues?
**A:** Quorum: Raft consensus, более надёжные, лучше производительность, рекомендуются. Mirrored: старый механизм, проблемы с consistency при network partition. Используй Quorum для новых систем.

### Q: Как масштабировать RabbitMQ?
**A:** 
- Consumers: добавить на очередь (конкурирующие)
- Throughput: sharding (несколько очередей), consistent hash exchange
- HA: clustering + quorum queues
- Федерация: связь между кластерами

### Q: Когда сообщение теряется?
**A:** 
1. Non-durable queue + restart
2. Non-persistent message + restart
3. Auto-ack + consumer crash
4. No publisher confirms + broker crash
5. Disk full

### Q: RabbitMQ vs Kafka — когда что?
**A:** RabbitMQ: task queues, RPC, гибкий routing, низкая latency, простые сценарии. Kafka: event streaming, replay, высокий throughput, event sourcing. RabbitMQ проще в операциях.

## Плюсы и минусы

### ✅ Плюсы
- Гибкий routing (exchanges)
- Низкая latency
- Простота (проще Kafka)
- Зрелая экосистема
- Management UI
- Множество протоколов (AMQP, MQTT, STOMP)

### ❌ Минусы
- Нет replay (сообщение удаляется)
- Throughput ниже Kafka
- Сложнее масштабировать горизонтально
- Память при накоплении сообщений

## Когда использовать RabbitMQ

✅ **Да:**
- Task/job queues
- RPC over messaging
- Сложный routing нужен
- Низкая latency важна
- Простота важнее throughput

❌ **Нет:**
- Event sourcing (нужен replay)
- Очень высокий throughput
- Long-term storage событий
- Stream processing
