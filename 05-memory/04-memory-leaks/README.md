# Memory Leaks в Go

GC не спасает от всех утечек!

## Типы утечек

### 1. Горутины-зомби

```go
// ❌ Утечка — горутина заблокирована навсегда
func leak() {
    ch := make(chan int)
    go func() {
        val := <-ch  // никто не отправит
        fmt.Println(val)
    }()
    // ch не используется, горутина висит вечно
}

// ✅ Fix: context для отмены
func noLeak(ctx context.Context) {
    ch := make(chan int)
    go func() {
        select {
        case val := <-ch:
            fmt.Println(val)
        case <-ctx.Done():
            return
        }
    }()
}
```

### 2. Незакрытые ресурсы

```go
// ❌ Утечка file descriptors
func leak() {
    f, _ := os.Open("file.txt")
    // забыли f.Close()
}

// ✅ Fix: defer
func noLeak() {
    f, err := os.Open("file.txt")
    if err != nil {
        return
    }
    defer f.Close()
}
```

### 3. Растущие map/slice

```go
// ❌ Утечка — map растёт бесконечно
var cache = make(map[string]Data)

func process(key string, data Data) {
    cache[key] = data  // никогда не удаляем
}

// ✅ Fix: LRU cache или TTL
type Cache struct {
    mu    sync.Mutex
    items map[string]cacheItem
}

func (c *Cache) cleanup() {
    c.mu.Lock()
    defer c.mu.Unlock()
    for k, v := range c.items {
        if time.Since(v.created) > ttl {
            delete(c.items, k)
        }
    }
}
```

### 4. Slice retain

```go
// ❌ Утечка — большой underlying array
func leak(data []byte) []byte {
    return data[:10]  // держит весь массив
}

// ✅ Fix: копирование
func noLeak(data []byte) []byte {
    result := make([]byte, 10)
    copy(result, data[:10])
    return result
}
```

### 5. String от большого slice

```go
// ❌ Утечка
func leak(data []byte) string {
    return string(data[:10])  // может держать весь data
}

// ✅ Fix: явное копирование
func noLeak(data []byte) string {
    return strings.Clone(string(data[:10]))  // Go 1.20+
}
```

### 6. time.After в цикле

```go
// ❌ Утечка таймеров
for {
    select {
    case <-ch:
        process()
    case <-time.After(time.Second):  // новый таймер каждый раз!
        timeout()
    }
}

// ✅ Fix: переиспользование
timer := time.NewTimer(time.Second)
defer timer.Stop()
for {
    select {
    case <-ch:
        if !timer.Stop() {
            <-timer.C
        }
        timer.Reset(time.Second)
        process()
    case <-timer.C:
        timer.Reset(time.Second)
        timeout()
    }
}
```

### 7. Finalizers держат объекты

```go
// ❌ Циклическая ссылка через finalizer
type Node struct {
    next *Node
}

func leak() {
    a := &Node{}
    b := &Node{next: a}
    a.next = b
    runtime.SetFinalizer(a, func(*Node) {})  // может предотвратить GC
}
```

## Диагностика утечек

### Количество горутин

```go
fmt.Println(runtime.NumGoroutine())
```

### pprof heap

```bash
go tool pprof http://localhost:6060/debug/pprof/heap
```

### pprof goroutine

```bash
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

### runtime.MemStats

```go
var m runtime.MemStats
runtime.ReadMemStats(&m)
fmt.Printf("HeapAlloc: %d\n", m.HeapAlloc)
fmt.Printf("HeapObjects: %d\n", m.HeapObjects)
```

## Senior Tips

1. Мониторь `runtime.NumGoroutine()` — рост = утечка
2. Всегда закрывай: файлы, соединения, тикеры
3. Используй context для отмены горутин
4. Slice от большого массива — копируй если нужна часть
5. Map не уменьшается — пересоздавай периодически

```go
// Пересоздание map для освобождения памяти
func shrinkMap(m map[string]int) map[string]int {
    newMap := make(map[string]int, len(m))
    for k, v := range m {
        newMap[k] = v
    }
    return newMap
}
```
