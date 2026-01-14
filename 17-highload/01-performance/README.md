# Performance Tuning

## Метрики производительности

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Performance Metrics                               │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Latency                    Throughput                             │
│   ┌─────────────────┐        ┌─────────────────┐                   │
│   │ P50  - медиана  │        │ RPS - requests  │                   │
│   │ P95  - 95%      │        │       per second│                   │
│   │ P99  - 99%      │        │ QPS - queries   │                   │
│   │ P99.9- 99.9%    │        │       per second│                   │
│   └─────────────────┘        └─────────────────┘                   │
│                                                                      │
│   Resource Utilization       Saturation                             │
│   ┌─────────────────┐        ┌─────────────────┐                   │
│   │ CPU %           │        │ Queue length    │                   │
│   │ Memory %        │        │ Wait time       │                   │
│   │ Disk I/O        │        │ Backpressure    │                   │
│   │ Network I/O     │        │                 │                   │
│   └─────────────────┘        └─────────────────┘                   │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

## Percentiles (важно!)

```
Latency distribution:
─────────────────────────────────────────────────────────
     P50      P90      P95      P99      P99.9    Max
     10ms     50ms     100ms    500ms    2s       10s
─────────────────────────────────────────────────────────

Почему P99 важнее среднего:
- Среднее скрывает outliers
- 1% медленных запросов при 1M RPS = 10,000 плохих запросов
- Пользователи запоминают худший опыт
```

---

## Профилирование Go

### pprof

```go
import _ "net/http/pprof"

func main() {
    go func() {
        http.ListenAndServe(":6060", nil)
    }()
    // ...
}
```

```bash
# CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Memory (heap)
go tool pprof http://localhost:6060/debug/pprof/heap

# Goroutines
go tool pprof http://localhost:6060/debug/pprof/goroutine

# Block (contention)
go tool pprof http://localhost:6060/debug/pprof/block

# Mutex contention
go tool pprof http://localhost:6060/debug/pprof/mutex

# Команды в pprof
top 20          # Топ функций
list funcName   # Исходный код
web             # Граф в браузере
```

### Benchmarks

```go
func BenchmarkFunction(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Function()
    }
}

func BenchmarkParallel(b *testing.B) {
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            Function()
        }
    })
}

// С аллокациями
func BenchmarkAllocs(b *testing.B) {
    b.ReportAllocs()
    for i := 0; i < b.N; i++ {
        Function()
    }
}
```

```bash
go test -bench=. -benchmem
go test -bench=. -benchtime=5s
go test -bench=. -cpuprofile=cpu.prof
go test -bench=. -memprofile=mem.prof
```

---

## Оптимизации Go

### Memory

```go
// Переиспользование через sync.Pool
var bufferPool = sync.Pool{
    New: func() interface{} {
        return make([]byte, 4096)
    },
}

func process() {
    buf := bufferPool.Get().([]byte)
    defer bufferPool.Put(buf)
    // use buf
}

// Предаллокация slices
data := make([]Item, 0, expectedSize)

// Избегать конкатенации строк в цикле
var sb strings.Builder
for _, s := range items {
    sb.WriteString(s)
}
result := sb.String()
```

### CPU

```go
// Избегать лишних аллокаций в hot path
// Использовать value receivers для маленьких структур
// Inline функции (компилятор делает автоматически для маленьких)

// Параллелизм
func processParallel(items []Item) {
    var wg sync.WaitGroup
    sem := make(chan struct{}, runtime.NumCPU())
    
    for _, item := range items {
        wg.Add(1)
        sem <- struct{}{}
        go func(item Item) {
            defer wg.Done()
            defer func() { <-sem }()
            process(item)
        }(item)
    }
    wg.Wait()
}
```

### I/O

```go
// Buffered I/O
reader := bufio.NewReader(file)
writer := bufio.NewWriter(file)

// Connection pooling
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(10)
db.SetConnMaxLifetime(5 * time.Minute)

// HTTP client reuse
var client = &http.Client{
    Timeout: 10 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:        100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:     90 * time.Second,
    },
}
```

---

## Caching

### Уровни кэширования

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Caching Layers                                    │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Client          CDN           App Cache       DB Cache            │
│   ┌─────┐       ┌─────┐        ┌─────┐        ┌─────┐              │
│   │Browser│────▶│Edge │───────▶│Redis│───────▶│Query│              │
│   │Cache │      │Cache│        │Memcached     │Cache│              │
│   └─────┘       └─────┘        └─────┘        └─────┘              │
│                                                                      │
│   ~ms            ~10ms          ~1ms           ~10ms                │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Cache strategies

| Стратегия | Описание | Когда использовать |
|-----------|----------|-------------------|
| Cache-Aside | Приложение управляет кэшем | Общий случай |
| Read-Through | Кэш сам загружает данные | Простота кода |
| Write-Through | Запись в кэш и БД синхронно | Консистентность |
| Write-Behind | Запись в кэш, асинхронно в БД | Производительность |
| Refresh-Ahead | Обновление до истечения TTL | Предсказуемые паттерны |

### Cache invalidation

```
"There are only two hard things in Computer Science: 
cache invalidation and naming things." — Phil Karlton
```

**Стратегии:**
- TTL (Time To Live)
- Event-based invalidation
- Version-based (cache key includes version)
- Write-through (invalidate on write)

### Cache problems

| Проблема | Описание | Решение |
|----------|----------|---------|
| Cache stampede | Много запросов при истечении | Locking, probabilistic early expiration |
| Cache penetration | Запросы несуществующих данных | Bloom filter, cache null values |
| Cache avalanche | Массовое истечение TTL | Randomized TTL, warm-up |
| Hot key | Один ключ перегружен | Replication, local cache |

---

## Database Optimization

### Индексы

```sql
-- B-tree (по умолчанию) - для =, <, >, BETWEEN, LIKE 'prefix%'
CREATE INDEX idx_user_email ON users(email);

-- Composite index - порядок важен!
CREATE INDEX idx_user_status_created ON users(status, created_at);
-- Работает для: status, status + created_at
-- НЕ работает для: только created_at

-- Covering index - все данные в индексе
CREATE INDEX idx_covering ON orders(user_id, status) INCLUDE (total);

-- Partial index
CREATE INDEX idx_active_users ON users(email) WHERE status = 'active';
```

### Query optimization

```sql
-- EXPLAIN ANALYZE
EXPLAIN ANALYZE SELECT * FROM users WHERE email = 'test@example.com';

-- Избегать SELECT *
SELECT id, name, email FROM users WHERE ...

-- Pagination
-- ПЛОХО: OFFSET для больших значений
SELECT * FROM items LIMIT 20 OFFSET 10000;

-- ХОРОШО: Cursor-based
SELECT * FROM items WHERE id > last_id ORDER BY id LIMIT 20;
```

### Connection pooling

```go
db.SetMaxOpenConns(25)      // Макс соединений
db.SetMaxIdleConns(10)      // Idle соединений
db.SetConnMaxLifetime(5 * time.Minute)
db.SetConnMaxIdleTime(1 * time.Minute)
```

---

## Вопросы на собеседовании

1. **Что такое P99 latency и почему важнее среднего?**
   - 99-й перцентиль - 99% запросов быстрее этого значения
   - Среднее скрывает outliers
   - При высоком RPS даже 1% - много запросов
   - Tail latency влияет на user experience

2. **Как профилировать Go приложение?**
   - pprof для CPU, memory, goroutines
   - Benchmarks с -benchmem
   - Trace для concurrency
   - Runtime metrics (GOGC, NumGoroutine)

3. **Какие оптимизации памяти в Go?**
   - sync.Pool для переиспользования объектов
   - Предаллокация slices/maps
   - Избегать string concatenation в циклах
   - Value receivers для маленьких структур
   - Escape analysis (go build -gcflags="-m")

4. **Что такое cache stampede и как решить?**
   - Много запросов при истечении кэша
   - Решения: locking, singleflight, probabilistic early expiration

5. **Как оптимизировать SQL запросы?**
   - EXPLAIN ANALYZE
   - Правильные индексы
   - Избегать SELECT *
   - Cursor-based pagination
   - Connection pooling

6. **Что такое N+1 problem?**
   - Один запрос для списка + N запросов для связанных данных
   - Решение: JOIN или batch loading

7. **Как выбрать TTL для кэша?**
   - Баланс между свежестью и нагрузкой
   - Зависит от частоты изменений
   - Randomize для избежания avalanche

8. **Что такое connection pooling и зачем?**
   - Переиспользование соединений
   - Избегает overhead создания соединений
   - Ограничивает нагрузку на БД

9. **Как измерить throughput системы?**
   - Load testing (k6, wrk, vegeta)
   - Постепенное увеличение нагрузки
   - Найти точку насыщения

10. **Что такое backpressure?**
    - Механизм замедления producer при перегрузке consumer
    - Bounded queues, rate limiting
    - Предотвращает OOM и cascade failures
