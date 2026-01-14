# sync — Примитивы синхронизации

## sync.Mutex — взаимное исключение

```go
var mu sync.Mutex
var count int

func increment() {
    mu.Lock()
    defer mu.Unlock()
    count++
}
```

## sync.RWMutex — читатели/писатели

```go
var mu sync.RWMutex
var data map[string]string

func read(key string) string {
    mu.RLock()         // много читателей одновременно
    defer mu.RUnlock()
    return data[key]
}

func write(key, value string) {
    mu.Lock()          // эксклюзивный доступ
    defer mu.Unlock()
    data[key] = value
}
```

## sync.WaitGroup — ожидание горутин

```go
var wg sync.WaitGroup

for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(i int) {
        defer wg.Done()
        // работа
    }(i)
}

wg.Wait()  // блокирует до Done() всех
```

## sync.Once — выполнить один раз

```go
var once sync.Once
var instance *Singleton

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}
```

## sync.Cond — условные переменные

```go
var mu sync.Mutex
var cond = sync.NewCond(&mu)
var ready bool

// Ожидающий
mu.Lock()
for !ready {
    cond.Wait()  // освобождает mutex и ждёт
}
// работа с данными
mu.Unlock()

// Сигнализирующий
mu.Lock()
ready = true
cond.Signal()    // разбудить одного
// cond.Broadcast()  // разбудить всех
mu.Unlock()
```

## sync.Map — concurrent map

```go
var m sync.Map

m.Store("key", "value")
v, ok := m.Load("key")
m.Delete("key")
v, loaded := m.LoadOrStore("key", "default")
v, loaded := m.LoadAndDelete("key")

m.Range(func(key, value any) bool {
    fmt.Println(key, value)
    return true  // продолжить итерацию
})
```

## sync.Pool — пул объектов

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

## sync/atomic — атомарные операции

```go
import "sync/atomic"

var counter int64

atomic.AddInt64(&counter, 1)
atomic.LoadInt64(&counter)
atomic.StoreInt64(&counter, 0)
atomic.CompareAndSwapInt64(&counter, old, new)

// Go 1.19+ atomic types
var counter atomic.Int64
counter.Add(1)
counter.Load()
counter.Store(0)
counter.CompareAndSwap(old, new)
```

## Когда что использовать

| Примитив | Когда |
|----------|-------|
| `Mutex` | защита данных от concurrent доступа |
| `RWMutex` | много читателей, редкие записи |
| `WaitGroup` | ждать завершения группы горутин |
| `Once` | ленивая инициализация, singleton |
| `Cond` | сложная координация (редко нужен) |
| `sync.Map` | много горутин, разные ключи |
| `Pool` | переиспользование дорогих объектов |
| `atomic` | простые счётчики, флаги |

## Senior Tips

1. Предпочитай каналы для коммуникации, mutex для защиты состояния
2. `sync.Map` медленнее обычной map + mutex для большинства случаев
3. Никогда не копируй sync примитивы (передавай по указателю)
4. `defer mu.Unlock()` сразу после `Lock()` — защита от panic
5. `RWMutex` имеет смысл только при соотношении чтений/записей > 10:1
