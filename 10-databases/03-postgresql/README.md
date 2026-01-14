# PostgreSQL — Архитектура и особенности

## Архитектура

### Процессы
- **Postmaster** — главный процесс, принимает соединения
- **Backend** — по одному на каждое соединение
- **Background workers** — autovacuum, WAL writer, checkpointer

### Память
- **Shared Buffers** — кэш страниц данных (обычно 25% RAM)
- **WAL Buffers** — буфер для Write-Ahead Log
- **Work Mem** — память для сортировки, hash joins (per operation)
- **Maintenance Work Mem** — для VACUUM, CREATE INDEX

### Хранение
- **Heap** — основное хранилище таблиц
- **TOAST** — хранение больших значений (>2KB)
- **WAL** — журнал транзакций для durability

## MVCC (Multi-Version Concurrency Control)

PostgreSQL не блокирует строки при чтении. Вместо этого:

1. Каждая строка имеет `xmin` (создавшая транзакция) и `xmax` (удалившая)
2. UPDATE создаёт новую версию строки
3. Транзакция видит только строки, видимые на момент snapshot
4. Старые версии удаляются VACUUM

**Преимущества:**
- Читатели не блокируют писателей
- Писатели не блокируют читателей
- Консистентные snapshot'ы

**Недостатки:**
- Bloat — накопление мёртвых строк
- Нужен VACUUM

## VACUUM

Очищает мёртвые строки (dead tuples).

### VACUUM
- Помечает место как свободное для переиспользования
- Не возвращает место ОС
- Не блокирует таблицу

### VACUUM FULL
- Перезаписывает таблицу, возвращает место ОС
- Блокирует таблицу полностью
- Использовать редко

### Autovacuum
- Автоматический VACUUM по порогам
- Настраивается per-table
- Не отключать!

## WAL (Write-Ahead Log)

Журнал всех изменений для durability и репликации.

1. Изменение записывается в WAL
2. WAL сбрасывается на диск (fsync)
3. Только потом COMMIT возвращается клиенту
4. Данные в heap записываются позже (checkpoint)

**Использование:**
- Crash recovery
- Point-in-time recovery
- Streaming replication

## Репликация

### Streaming Replication
- Физическая репликация (побайтовая копия)
- Primary → Standby
- Асинхронная или синхронная
- Standby read-only

### Logical Replication
- Репликация на уровне строк
- Можно реплицировать отдельные таблицы
- Между разными версиями PostgreSQL
- Subscriber может быть writable

## Партиционирование

Разделение большой таблицы на части.

### По диапазону (Range)
```sql
PARTITION BY RANGE (created_at)
```
Для time-series данных.

### По списку (List)
```sql
PARTITION BY LIST (country)
```
Для категорий.

### По хэшу (Hash)
```sql
PARTITION BY HASH (user_id)
```
Для равномерного распределения.

**Преимущества:**
- Быстрое удаление старых данных (DROP PARTITION)
- Partition pruning в запросах
- Параллельные операции

## Типовые вопросы

### Q: Как работает MVCC в PostgreSQL?
**A:** Каждая строка имеет версию (xmin/xmax). UPDATE создаёт новую версию. Транзакция видит snapshot на момент начала. Старые версии удаляет VACUUM. Читатели не блокируют писателей.

### Q: Зачем нужен VACUUM?
**A:** Очищает мёртвые строки после UPDATE/DELETE. Без него таблица растёт бесконечно (bloat). Autovacuum делает это автоматически.

### Q: Разница между VACUUM и VACUUM FULL?
**A:** VACUUM помечает место свободным, не блокирует. VACUUM FULL перезаписывает таблицу, возвращает место ОС, но блокирует полностью.

### Q: Что такое WAL и зачем он нужен?
**A:** Write-Ahead Log — журнал изменений. Обеспечивает durability (crash recovery), репликацию, point-in-time recovery. Изменения сначала в WAL, потом в данные.

### Q: Когда использовать партиционирование?
**A:** Таблицы >100GB, time-series данные, нужно быстро удалять старые данные. Упрощает maintenance, ускоряет запросы с partition pruning.

### Q: Как PostgreSQL обрабатывает NULL?
**A:** NULL ≠ NULL (сравнение даёт NULL, не TRUE). Используй IS NULL / IS NOT NULL. В индексах NULL хранится. В UNIQUE constraint несколько NULL допустимы.

### Q: Что такое bloat и как с ним бороться?
**A:** Накопление мёртвых строк из-за MVCC. Решения: правильная настройка autovacuum, pg_repack для online перестройки, мониторинг bloat.

## Особенности PostgreSQL

### JSONB
- Бинарный JSON, быстрый доступ к полям
- Индексируется (GIN)
- Операторы: `->`, `->>`, `@>`, `?`

### Arrays
- Нативные массивы любого типа
- Индексируются (GIN)
- Операторы: `@>`, `<@`, `&&`

### LISTEN/NOTIFY
- Pub/Sub внутри PostgreSQL
- Для real-time уведомлений
- Не персистентный (в отличие от очередей)

### CTEs (WITH queries)
- Читаемые сложные запросы
- Recursive CTE для иерархий
- В PostgreSQL 12+ могут быть inlined

### Window Functions
- Аналитика без GROUP BY
- ROW_NUMBER, RANK, LAG, LEAD
- Агрегаты по "окну" строк
