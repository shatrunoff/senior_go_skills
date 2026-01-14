# Fault Tolerance (Отказоустойчивость)

## Основные концепции

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Reliability Concepts                              │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Availability              Durability              Reliability     │
│   ┌─────────────┐          ┌─────────────┐        ┌─────────────┐  │
│   │ Система     │          │ Данные не   │        │ Система     │  │
│   │ доступна    │          │ теряются    │        │ работает    │  │
│   │             │          │             │        │ корректно   │  │
│   │ 99.9% =     │          │ 99.999999%  │        │             │  │
│   │ 8.76 hrs/yr │          │ (11 nines)  │        │             │  │
│   └─────────────┘          └─────────────┘        └─────────────┘  │
│                                                                      │
│   MTBF (Mean Time Between Failures)                                 │
│   MTTR (Mean Time To Recovery)                                      │
│   Availability = MTBF / (MTBF + MTTR)                              │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

## Availability Levels

| Level | Downtime/year | Downtime/month | Downtime/week |
|-------|---------------|----------------|---------------|
| 99% | 3.65 days | 7.31 hours | 1.68 hours |
| 99.9% | 8.76 hours | 43.83 min | 10.08 min |
| 99.99% | 52.6 min | 4.38 min | 1.01 min |
| 99.999% | 5.26 min | 26.3 sec | 6.05 sec |

---

## Failure Types

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Types of Failures                                 │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Crash Failure        Omission Failure       Byzantine Failure     │
│   ┌─────────────┐     ┌─────────────┐        ┌─────────────┐       │
│   │ Сервер      │     │ Потеря      │        │ Произвольное│       │
│   │ падает      │     │ сообщений   │        │ поведение   │       │
│   │             │     │             │        │ (malicious) │       │
│   └─────────────┘     └─────────────┘        └─────────────┘       │
│                                                                      │
│   Timing Failure       Network Partition                            │
│   ┌─────────────┐     ┌─────────────┐                              │
│   │ Слишком     │     │ Сеть        │                              │
│   │ долгий      │     │ разделена   │                              │
│   │ ответ       │     │             │                              │
│   └─────────────┘     └─────────────┘                              │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Resilience Patterns

### Circuit Breaker

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Circuit Breaker States                            │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   ┌──────────┐         failures          ┌──────────┐              │
│   │  CLOSED  │ ─────────────────────────▶│   OPEN   │              │
│   │          │                           │          │              │
│   │ Requests │                           │ Requests │              │
│   │ pass     │                           │ fail     │              │
│   │ through  │                           │ fast     │              │
│   └──────────┘                           └────┬─────┘              │
│        ▲                                      │                     │
│        │                                      │ timeout             │
│        │ success                              ▼                     │
│        │                               ┌──────────┐                │
│        └───────────────────────────────│HALF-OPEN │                │
│                                        │          │                │
│                                        │ Test     │                │
│                                        │ requests │                │
│                                        └──────────┘                │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

```go
// Пример с sony/gobreaker
cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
    Name:        "my-service",
    MaxRequests: 3,                    // В half-open
    Interval:    10 * time.Second,     // Сброс счётчиков
    Timeout:     30 * time.Second,     // Open → Half-open
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        return counts.ConsecutiveFailures > 5
    },
})

result, err := cb.Execute(func() (interface{}, error) {
    return callExternalService()
})
```

### Retry with Backoff

```go
// Exponential backoff with jitter
func retryWithBackoff(fn func() error, maxRetries int) error {
    var err error
    for i := 0; i < maxRetries; i++ {
        err = fn()
        if err == nil {
            return nil
        }
        
        // Exponential backoff: 100ms, 200ms, 400ms, 800ms...
        backoff := time.Duration(1<<uint(i)) * 100 * time.Millisecond
        
        // Jitter: ±25%
        jitter := time.Duration(rand.Float64()*0.5-0.25) * backoff
        
        time.Sleep(backoff + jitter)
    }
    return err
}
```

**Когда НЕ делать retry:**
- Non-idempotent операции (без идемпотентного ключа)
- 4xx ошибки (клиентские)
- Бизнес-ошибки

### Timeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

result, err := service.Call(ctx, request)
if errors.Is(err, context.DeadlineExceeded) {
    // Timeout
}
```

**Типы timeout:**
- Connection timeout: установка соединения
- Read/Write timeout: операции I/O
- Request timeout: весь запрос
- Idle timeout: неактивное соединение

### Bulkhead

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Bulkhead Pattern                                  │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Без Bulkhead:                С Bulkhead:                          │
│   ┌─────────────────────┐     ┌─────────────────────┐              │
│   │ Shared Thread Pool  │     │ ┌─────┐ ┌─────┐    │              │
│   │                     │     │ │Pool │ │Pool │    │              │
│   │ Service A ──────────│     │ │  A  │ │  B  │    │              │
│   │ Service B ──────────│     │ └─────┘ └─────┘    │              │
│   │ Service C ──────────│     │ ┌─────┐            │              │
│   │                     │     │ │Pool │            │              │
│   │ Один сервис может   │     │ │  C  │            │              │
│   │ исчерпать все       │     │ └─────┘            │              │
│   │ ресурсы             │     │ Изоляция           │              │
│   └─────────────────────┘     └─────────────────────┘              │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

```go
// Semaphore-based bulkhead
type Bulkhead struct {
    sem chan struct{}
}

func NewBulkhead(size int) *Bulkhead {
    return &Bulkhead{sem: make(chan struct{}, size)}
}

func (b *Bulkhead) Execute(fn func() error) error {
    select {
    case b.sem <- struct{}{}:
        defer func() { <-b.sem }()
        return fn()
    default:
        return ErrBulkheadFull
    }
}
```

### Rate Limiting

```go
import "golang.org/x/time/rate"

// Token bucket
limiter := rate.NewLimiter(rate.Limit(100), 10) // 100 RPS, burst 10

func handler(w http.ResponseWriter, r *http.Request) {
    if !limiter.Allow() {
        http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
        return
    }
    // process request
}
```

**Алгоритмы:**
- Token Bucket: накопление токенов, burst
- Leaky Bucket: постоянная скорость
- Fixed Window: счётчик за период
- Sliding Window: более точный

### Fallback

```go
func getData(ctx context.Context, id string) (*Data, error) {
    // Попытка получить из primary
    data, err := primaryService.Get(ctx, id)
    if err == nil {
        return data, nil
    }
    
    // Fallback на cache
    data, err = cache.Get(ctx, id)
    if err == nil {
        return data, nil
    }
    
    // Fallback на default
    return &Data{ID: id, Value: "default"}, nil
}
```

---

## Redundancy

### Active-Passive (Failover)

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Active-Passive                                    │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   ┌─────────┐                    ┌─────────┐                       │
│   │ Active  │ ──── heartbeat ───▶│ Passive │                       │
│   │ Primary │                    │ Standby │                       │
│   └────┬────┘                    └────┬────┘                       │
│        │                              │                             │
│        │ ◀── traffic                  │ (idle)                     │
│        │                              │                             │
│   При падении Active:                 │                             │
│        │                              │                             │
│        ✗                         ┌────┴────┐                       │
│                                  │ Active  │ ◀── traffic           │
│                                  │ (was    │                       │
│                                  │ Passive)│                       │
│                                  └─────────┘                       │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Active-Active

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Active-Active                                     │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│                    Load Balancer                                    │
│                         │                                           │
│              ┌──────────┼──────────┐                               │
│              ▼          ▼          ▼                               │
│         ┌─────────┐ ┌─────────┐ ┌─────────┐                       │
│         │ Active  │ │ Active  │ │ Active  │                       │
│         │ Node 1  │ │ Node 2  │ │ Node 3  │                       │
│         └─────────┘ └─────────┘ └─────────┘                       │
│                                                                      │
│   + Лучшее использование ресурсов                                  │
│   + Нет простоя при failover                                       │
│   - Сложнее (state synchronization)                                │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Graceful Degradation

```go
func getRecommendations(ctx context.Context, userID string) (*Recommendations, error) {
    // Попытка получить персонализированные рекомендации
    recs, err := mlService.GetPersonalized(ctx, userID)
    if err == nil {
        return recs, nil
    }
    
    log.Warn("ML service unavailable, falling back", "error", err)
    
    // Fallback: популярные товары (из кэша)
    recs, err = cache.GetPopular(ctx)
    if err == nil {
        return recs, nil
    }
    
    // Fallback: статический список
    return &Recommendations{Items: defaultItems}, nil
}
```

---

## Health Checks

```go
type HealthChecker struct {
    checks map[string]func(context.Context) error
}

func (h *HealthChecker) Check(ctx context.Context) HealthStatus {
    status := HealthStatus{
        Status: "healthy",
        Checks: make(map[string]CheckResult),
    }
    
    for name, check := range h.checks {
        start := time.Now()
        err := check(ctx)
        
        result := CheckResult{
            Duration: time.Since(start),
        }
        
        if err != nil {
            result.Status = "unhealthy"
            result.Error = err.Error()
            status.Status = "unhealthy"
        } else {
            result.Status = "healthy"
        }
        
        status.Checks[name] = result
    }
    
    return status
}

// Liveness: приложение живо (не зависло)
// Readiness: готово принимать трафик
// Startup: для медленного старта
```

---

## Chaos Engineering

**Принципы:**
1. Определить "steady state" (нормальное поведение)
2. Гипотеза: система выдержит сбой X
3. Внедрить сбой в production (контролируемо)
4. Проверить гипотезу
5. Улучшить систему

**Типы экспериментов:**
- Kill instances
- Network latency/partition
- CPU/Memory stress
- Disk failure
- Clock skew

**Инструменты:**
- Chaos Monkey (Netflix)
- Litmus (Kubernetes)
- Gremlin
- Chaos Mesh

---

## Вопросы на собеседовании

1. **Что такое Circuit Breaker?**
   - Паттерн защиты от каскадных сбоев
   - Состояния: Closed → Open → Half-Open
   - При ошибках "размыкается" и fail fast
   - Периодически проверяет восстановление

2. **Разница между retry и circuit breaker?**
   - Retry: повторяет при временных ошибках
   - Circuit Breaker: прекращает попытки при постоянных
   - Используются вместе

3. **Что такое exponential backoff?**
   - Увеличение задержки между retry
   - 100ms → 200ms → 400ms → 800ms
   - Jitter для избежания thundering herd

4. **Что такое bulkhead pattern?**
   - Изоляция ресурсов между компонентами
   - Сбой одного не влияет на другие
   - Thread pools, connection pools, semaphores

5. **Как реализовать graceful degradation?**
   - Fallback на кэш
   - Fallback на default значения
   - Отключение non-critical features
   - Показать частичные данные

6. **Разница между liveness и readiness probes?**
   - Liveness: приложение живо? Нет → перезапуск
   - Readiness: готово к трафику? Нет → убрать из LB
   - Startup: для медленного старта

7. **Что такое failover?**
   - Переключение на резервную систему при сбое
   - Active-Passive: standby ждёт
   - Active-Active: все работают

8. **Как избежать cascading failures?**
   - Circuit Breaker
   - Timeouts
   - Bulkhead
   - Rate limiting
   - Graceful degradation

9. **Что такое chaos engineering?**
   - Намеренное внедрение сбоев
   - Проверка устойчивости системы
   - Выявление слабых мест до production incidents

10. **Когда НЕ делать retry?**
    - Non-idempotent операции
    - 4xx ошибки (клиентские)
    - Бизнес-ошибки
    - Когда circuit breaker открыт

11. **Что такое thundering herd?**
    - Много клиентов одновременно retry
    - Перегружает восстанавливающийся сервис
    - Решение: jitter, exponential backoff

12. **Как рассчитать availability?**
    - Availability = MTBF / (MTBF + MTTR)
    - 99.9% = 8.76 часов downtime в год
    - Для цепочки сервисов: перемножаем
