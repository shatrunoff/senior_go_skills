# Garbage Collector

## Алгоритм

Go использует **concurrent, tri-color, mark-and-sweep** GC.

### Tri-color marking

- **Белый** — не посещён, кандидат на удаление
- **Серый** — посещён, но потомки не проверены
- **Чёрный** — посещён, все потомки проверены

### Фазы GC

1. **Mark Setup** — STW, включение write barrier
2. **Marking** — concurrent, обход графа объектов
3. **Mark Termination** — STW, завершение маркировки
4. **Sweeping** — concurrent, освобождение белых объектов

STW (Stop-The-World) паузы обычно < 1ms.

## Когда запускается GC

```go
// Автоматически при:
// - Heap вырос в 2 раза (GOGC=100 по умолчанию)
// - Прошло время с последнего GC

// Вручную
runtime.GC()
```

## GOGC — настройка агрессивности

```bash
GOGC=100   # default: GC при 2x heap
GOGC=200   # GC при 3x heap (реже, больше памяти)
GOGC=50    # GC при 1.5x heap (чаще, меньше памяти)
GOGC=off   # отключить GC
```

```go
debug.SetGCPercent(100)  // программно
```

## GOMEMLIMIT (Go 1.19+)

Мягкий лимит памяти.

```bash
GOMEMLIMIT=1GiB
```

```go
debug.SetMemoryLimit(1 << 30)  // 1GB
```

GC будет работать агрессивнее при приближении к лимиту.

## Мониторинг GC

### runtime.MemStats

```go
var m runtime.MemStats
runtime.ReadMemStats(&m)

fmt.Printf("Alloc: %d MB\n", m.Alloc/1024/1024)
fmt.Printf("TotalAlloc: %d MB\n", m.TotalAlloc/1024/1024)
fmt.Printf("Sys: %d MB\n", m.Sys/1024/1024)
fmt.Printf("NumGC: %d\n", m.NumGC)
fmt.Printf("PauseTotalNs: %d ms\n", m.PauseTotalNs/1e6)
```

### GODEBUG

```bash
GODEBUG=gctrace=1 ./myapp
```

Вывод:
```
gc 1 @0.012s 2%: 0.026+0.44+0.003 ms clock, 0.21+0.40/0.84/0+0.024 ms cpu, 4->4->0 MB, 5 MB goal, 8 P
```

- `gc 1` — номер GC
- `@0.012s` — время с запуска
- `2%` — % CPU на GC
- `4->4->0 MB` — heap до → heap после маркировки → live heap
- `5 MB goal` — целевой размер heap

## Оптимизация для GC

### Меньше аллокаций

```go
// ❌ Много аллокаций
for i := 0; i < 1000; i++ {
    s := fmt.Sprintf("item-%d", i)
    process(s)
}

// ✅ Переиспользование
var buf strings.Builder
for i := 0; i < 1000; i++ {
    buf.Reset()
    buf.WriteString("item-")
    buf.WriteString(strconv.Itoa(i))
    process(buf.String())
}
```

### sync.Pool

```go
var pool = sync.Pool{
    New: func() any { return new(bytes.Buffer) },
}

func process() {
    buf := pool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        pool.Put(buf)
    }()
    // использовать buf
}
```

### Предаллокация

```go
// ❌ Растёт динамически
var items []Item
for _, v := range data {
    items = append(items, process(v))
}

// ✅ Одна аллокация
items := make([]Item, 0, len(data))
for _, v := range data {
    items = append(items, process(v))
}
```

## Senior Tips

1. GC паузы в Go обычно < 1ms
2. GOGC=off только для короткоживущих программ
3. GOMEMLIMIT — для контейнеров с лимитом памяти
4. Меньше указателей = быстрее GC (меньше сканировать)
5. `runtime.GC()` в production — почти никогда не нужен
