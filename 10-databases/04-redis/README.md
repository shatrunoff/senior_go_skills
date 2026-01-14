# Redis — Архитектура и применение

## Что такое Redis

In-memory data structure store. Используется как:
- Кэш
- База данных
- Message broker
- Session store

## Структуры данных

### Strings
Базовый тип. До 512MB. Используется для:
- Кэширование (JSON, сериализованные объекты)
- Счётчики (INCR/DECR атомарны)
- Распределённые блокировки (SETNX)

### Hashes
Словарь внутри ключа. Для:
- Объекты с полями (user:1 → {name, email, age})
- Экономия памяти vs отдельные ключи

### Lists
Двусвязный список. Для:
- Очереди (LPUSH/RPOP)
- Стеки (LPUSH/LPOP)
- Последние N элементов

### Sets
Уникальные значения без порядка. Для:
- Теги, категории
- Уникальные посетители
- Операции над множествами (пересечение, объединение)

### Sorted Sets
Уникальные значения с score. Для:
- Leaderboards (рейтинги)
- Rate limiting (по timestamp)
- Priority queues

### Streams (Redis 5.0+)
Append-only log. Для:
- Event sourcing
- Message queues с consumer groups

## Persistence

### RDB (Snapshotting)
- Периодические снимки на диск
- Компактный формат
- Быстрый restart
- Можно потерять данные между снимками

### AOF (Append Only File)
- Логирование каждой операции
- Более надёжный
- Больше места, медленнее restart
- Режимы: always, everysec, no

### Рекомендация
Использовать оба: AOF для durability, RDB для быстрого восстановления.

## Репликация

### Master-Replica
- Асинхронная репликация
- Replica read-only
- Для масштабирования чтения и failover

### Redis Sentinel
- Мониторинг master/replica
- Автоматический failover
- Service discovery

### Redis Cluster
- Шардинг данных по узлам
- 16384 hash slots
- Автоматический failover
- Масштабирование записи

## Типичные use cases

### Кэширование
```
Cache-Aside: проверь кэш → если нет, загрузи из БД → сохрани в кэш
Write-Through: пиши в кэш и БД одновременно
Write-Behind: пиши в кэш, асинхронно в БД
```

**TTL обязателен** — иначе память закончится.

### Session Store
- Быстрый доступ
- TTL для автоистечения
- Масштабируется горизонтально

### Rate Limiting
Sliding window с Sorted Set:
- Score = timestamp
- Удаляем старые записи
- Считаем оставшиеся

### Distributed Lock
```
SETNX lock:resource "owner" EX 10
```
- Атомарная установка если не существует
- TTL для защиты от deadlock
- Проверяй owner при освобождении

### Pub/Sub
- Real-time уведомления
- Не персистентный (fire-and-forget)
- Для персистентности используй Streams

### Leaderboard
Sorted Set:
- ZADD для добавления/обновления score
- ZRANK для позиции
- ZRANGE для топ-N

## Типовые вопросы

### Q: Когда использовать Redis vs Memcached?
**A:** Redis: нужны структуры данных (lists, sets, sorted sets), persistence, репликация, pub/sub. Memcached: простой кэш key-value, multi-threaded (лучше для простых случаев).

### Q: Как Redis обеспечивает атомарность?
**A:** Single-threaded event loop. Команды выполняются последовательно. Для сложных операций — Lua scripts или MULTI/EXEC.

### Q: Что произойдёт при нехватке памяти?
**A:** Зависит от maxmemory-policy:
- noeviction — ошибка на запись
- allkeys-lru — удаляет least recently used
- volatile-lru — LRU только среди ключей с TTL
- allkeys-random — случайное удаление

### Q: Как реализовать distributed lock?
**A:** SETNX с TTL. Проблемы: clock drift, split brain. Для надёжности — Redlock алгоритм (несколько независимых Redis).

### Q: Redis Cluster vs Sentinel?
**A:** Sentinel — HA для single master (failover). Cluster — шардинг + HA, масштабирование записи. Cluster сложнее, но для больших данных.

### Q: Как избежать cache stampede?
**A:** 
- Lock при обновлении (один обновляет, остальные ждут)
- Probabilistic early expiration
- Background refresh до истечения TTL

### Q: Почему Redis single-threaded и это не проблема?
**A:** Bottleneck обычно сеть, не CPU. Single-thread упрощает код, нет блокировок. Redis 6+ имеет I/O threads для сети, но команды всё ещё single-threaded.

## Лучшие практики

1. **TTL на всё** — избегай memory leaks
2. **Короткие ключи** — экономия памяти
3. **Пайплайнинг** — batch операции
4. **Избегай больших ключей** — блокируют event loop
5. **Мониторинг** — memory, connections, slow log
6. **Не используй KEYS в production** — блокирует, используй SCAN
