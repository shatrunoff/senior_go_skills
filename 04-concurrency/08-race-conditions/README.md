# Race Conditions — Гонки данных

## Что такое data race

Две горутины одновременно обращаются к одной переменной, и хотя бы одна пишет.

```go
// ❌ Data race!
var counter int

go func() { counter++ }()
go func() { counter++ }()
// Результат непредсказуем
```

## Детектор гонок

```bash
go run -race main.go
go test -race ./...
go build -race
```

Замедляет программу в 2-10 раз, но находит гонки.

## Типичные гонки

### 1. Неатомарный инкремент

```go
// ❌ Race
var n int
go func() { n++ }()
go func() { n++ }()

// ✅ Fix: atomic
var n atomic.Int64
go func() { n.Add(1) }()
go func() { n.Add(1) }()

// ✅ Fix: mutex
var mu sync.Mutex
var n int
go func() {
    mu.Lock()
    n++
    mu.Unlock()
}()
```

### 2. Чтение-модификация-запись

```go
// ❌ Race
if cache[key] == nil {
    cache[key] = compute(key)
}

// ✅ Fix
mu.Lock()
if cache[key] == nil {
    cache[key] = compute(key)
}
mu.Unlock()
```

### 3. Slice append

```go
// ❌ Race
var results []int
for i := 0; i < 10; i++ {
    go func(i int) {
        results = append(results, i)  // race!
    }(i)
}

// ✅ Fix: mutex
var mu sync.Mutex
for i := 0; i < 10; i++ {
    go func(i int) {
        mu.Lock()
        results = append(results, i)
        mu.Unlock()
    }(i)
}

// ✅ Fix: channel
ch := make(chan int, 10)
for i := 0; i < 10; i++ {
    go func(i int) { ch <- i }(i)
}
for i := 0; i < 10; i++ {
    results = append(results, <-ch)
}
```

### 4. Map concurrent access

```go
// ❌ Race (и возможный crash!)
m := make(map[string]int)
go func() { m["a"] = 1 }()
go func() { _ = m["a"] }()

// ✅ Fix: sync.Map
var m sync.Map
go func() { m.Store("a", 1) }()
go func() { m.Load("a") }()

// ✅ Fix: RWMutex
var mu sync.RWMutex
go func() {
    mu.Lock()
    m["a"] = 1
    mu.Unlock()
}()
go func() {
    mu.RLock()
    _ = m["a"]
    mu.RUnlock()
}()
```

### 5. Закрытие канала

```go
// ❌ Race — кто закроет?
go func() { close(ch) }()
go func() { close(ch) }()  // panic: close of closed channel

// ✅ Fix: sync.Once
var once sync.Once
closeFunc := func() { close(ch) }
go func() { once.Do(closeFunc) }()
go func() { once.Do(closeFunc) }()
```

### 6. Переменная цикла (до Go 1.22)

```go
// ❌ Race (до Go 1.22)
for _, item := range items {
    go func() {
        process(item)  // все видят последний item
    }()
}

// ✅ Fix
for _, item := range items {
    item := item  // shadow
    go func() {
        process(item)
    }()
}
```

## Паттерны избежания гонок

### Confinement — владение данными

```go
// Каждая горутина владеет своими данными
func worker(id int, jobs <-chan Job, results chan<- Result) {
    for job := range jobs {
        result := process(job)  // локальная переменная
        results <- result
    }
}
```

### Immutability

```go
// Не изменяй, создавай новое
type Config struct {
    Value int
}

var config atomic.Pointer[Config]

func updateConfig(newValue int) {
    config.Store(&Config{Value: newValue})
}
```

### Copy on read

```go
func getSnapshot() []Item {
    mu.RLock()
    defer mu.RUnlock()
    
    snapshot := make([]Item, len(items))
    copy(snapshot, items)
    return snapshot
}
```

## Senior Tips

1. Всегда запускай тесты с `-race` в CI
2. Race detector не находит все гонки — только те, что произошли
3. Map без синхронизации может крашнуть программу
4. Чтение и запись bool/int тоже требуют синхронизации
5. "Работает на моей машине" ≠ нет гонок

```bash
# В CI
go test -race -count=10 ./...
```
