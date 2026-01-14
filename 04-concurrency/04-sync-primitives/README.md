# Sync примитивы

## sync.Mutex

```go
var mu sync.Mutex
var count int

func increment() {
    mu.Lock()
    defer mu.Unlock()
    count++
}
```

## sync.RWMutex

Много читателей ИЛИ один писатель.

```go
var mu sync.RWMutex
var cache map[string]string

func get(key string) string {
    mu.RLock()
    defer mu.RUnlock()
    return cache[key]
}

func set(key, value string) {
    mu.Lock()
    defer mu.Unlock()
    cache[key] = value
}
```

## sync.WaitGroup

```go
var wg sync.WaitGroup

for i := 0; i < 10; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        work()
    }()
}

wg.Wait()
```

## sync.Once

Выполнить ровно один раз (thread-safe singleton).

```go
var once sync.Once
var instance *DB

func GetDB() *DB {
    once.Do(func() {
        instance = connectDB()
    })
    return instance
}
```

## sync.Cond

Условные переменные — ждать условия.

```go
var mu sync.Mutex
var cond = sync.NewCond(&mu)
var ready bool

// Ожидающий
func waiter() {
    mu.Lock()
    for !ready {
        cond.Wait()  // атомарно: unlock + sleep + lock
    }
    // работа
    mu.Unlock()
}

// Сигнализирующий
func signaler() {
    mu.Lock()
    ready = true
    cond.Signal()     // разбудить одного
    // cond.Broadcast() // разбудить всех
    mu.Unlock()
}
```

## sync.Map

Concurrent map (специальные случаи).

```go
var m sync.Map

m.Store("key", "value")
v, ok := m.Load("key")
m.Delete("key")
v, loaded := m.LoadOrStore("key", "default")
m.Range(func(k, v any) bool {
    fmt.Println(k, v)
    return true  // continue
})
```

Когда использовать:
- Ключи пишутся один раз, читаются много
- Много горутин работают с разными ключами

## sync.Pool

Переиспользование объектов (уменьшает GC pressure).

```go
var bufPool = sync.Pool{
    New: func() any {
        return new(bytes.Buffer)
    },
}

func process() {
    buf := bufPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufPool.Put(buf)
    }()
    // использовать buf
}
```

## sync/atomic

Атомарные операции без mutex.

```go
var counter int64

atomic.AddInt64(&counter, 1)
atomic.LoadInt64(&counter)
atomic.StoreInt64(&counter, 0)
atomic.CompareAndSwapInt64(&counter, old, new)

// Go 1.19+ — типизированные атомики
var counter atomic.Int64
counter.Add(1)
counter.Load()
counter.Store(0)
```

## Когда что использовать

| Примитив | Когда |
|----------|-------|
| Mutex | защита shared state |
| RWMutex | много чтений, мало записей |
| WaitGroup | ждать группу горутин |
| Once | lazy init, singleton |
| Cond | сложная координация |
| sync.Map | append-only map, disjoint keys |
| Pool | частое создание/удаление объектов |
| atomic | простые счётчики, флаги |

## Senior Tips

1. Никогда не копируй sync примитивы
2. `defer mu.Unlock()` сразу после `Lock()`
3. Держи критическую секцию минимальной
4. RWMutex выгоден при ratio read/write > 10:1
5. sync.Map обычно медленнее map+Mutex

```go
// ❌ Плохо — копирование mutex
type Counter struct {
    mu sync.Mutex
    n  int
}
c2 := c1  // копирует mutex!

// ✅ Хорошо — передавай по указателю
func (c *Counter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.n++
}
```
