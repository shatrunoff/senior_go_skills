# Техники оптимизации

## 1. Предаллокация slice/map

```go
// ❌ Много реаллокаций
var items []Item
for _, v := range data {
    items = append(items, v)
}

// ✅ Одна аллокация
items := make([]Item, 0, len(data))
for _, v := range data {
    items = append(items, v)
}

// ✅ Map тоже
m := make(map[string]int, expectedSize)
```

## 2. strings.Builder вместо конкатенации

```go
// ❌ O(n²) аллокаций
var s string
for _, part := range parts {
    s += part
}

// ✅ O(n)
var b strings.Builder
b.Grow(estimatedSize)  // опционально
for _, part := range parts {
    b.WriteString(part)
}
s := b.String()
```

## 3. sync.Pool для частых аллокаций

```go
var bufPool = sync.Pool{
    New: func() any {
        return make([]byte, 4096)
    },
}

func process() {
    buf := bufPool.Get().([]byte)
    defer bufPool.Put(buf)
    // использовать buf
}
```

## 4. Избегай интерфейсов в hot path

```go
// ❌ Аллокация при boxing
func sum(nums []int) int {
    var total interface{} = 0
    for _, n := range nums {
        total = total.(int) + n
    }
    return total.(int)
}

// ✅ Конкретный тип
func sum(nums []int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```

## 5. Передача по значению vs указателю

```go
// Маленькие структуры — по значению (на стеке)
type Point struct { X, Y int }
func process(p Point) { ... }

// Большие структуры — по указателю
type BigStruct struct { data [1024]byte }
func process(b *BigStruct) { ... }
```

Граница ~64-128 байт.

## 6. Избегай defer в tight loops

```go
// ❌ Overhead на каждой итерации
for _, item := range items {
    mu.Lock()
    defer mu.Unlock()  // defer накапливается!
    process(item)
}

// ✅ Явный unlock
for _, item := range items {
    mu.Lock()
    process(item)
    mu.Unlock()
}

// ✅ Или вынеси в функцию
for _, item := range items {
    processWithLock(item)
}

func processWithLock(item Item) {
    mu.Lock()
    defer mu.Unlock()
    process(item)
}
```

## 7. Используй copy вместо append

```go
// ❌ Может реаллоцировать
result := append([]byte{}, data...)

// ✅ Явное копирование
result := make([]byte, len(data))
copy(result, data)
```

## 8. Избегай reflect в hot path

```go
// ❌ Медленно
func process(v interface{}) {
    val := reflect.ValueOf(v)
    // ...
}

// ✅ Type switch или generics
func process[T any](v T) {
    // ...
}
```

## 9. Переиспользуй буферы

```go
// ❌ Новый буфер каждый раз
func encode(v interface{}) ([]byte, error) {
    var buf bytes.Buffer
    err := json.NewEncoder(&buf).Encode(v)
    return buf.Bytes(), err
}

// ✅ Переиспользование
var bufPool = sync.Pool{
    New: func() any { return new(bytes.Buffer) },
}

func encode(v interface{}) ([]byte, error) {
    buf := bufPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufPool.Put(buf)
    }()
    
    err := json.NewEncoder(buf).Encode(v)
    result := make([]byte, buf.Len())
    copy(result, buf.Bytes())
    return result, err
}
```

## 10. Batch операции

```go
// ❌ Много syscalls
for _, item := range items {
    db.Insert(item)
}

// ✅ Batch insert
db.InsertBatch(items)
```

## 11. Используй unsafe для zero-copy (осторожно!)

```go
// String → []byte без копирования (read-only!)
func stringToBytes(s string) []byte {
    return unsafe.Slice(unsafe.StringData(s), len(s))
}
```

## 12. Структура полей — выравнивание

```go
// ❌ 24 байта (padding)
type Bad struct {
    a bool   // 1 + 7 padding
    b int64  // 8
    c bool   // 1 + 7 padding
}

// ✅ 16 байт
type Good struct {
    b int64  // 8
    a bool   // 1
    c bool   // 1 + 6 padding
}
```

## Порядок оптимизации

1. **Алгоритм** — O(n²) → O(n log n)
2. **Аллокации** — меньше = лучше
3. **Кэширование** — не вычисляй дважды
4. **Параллелизм** — если CPU-bound
5. **Микрооптимизации** — только после профилирования

## Senior Tips

1. Сначала профилируй, потом оптимизируй
2. Оптимизируй hot path, не весь код
3. Читаемость важнее микрооптимизаций
4. Бенчмарки до и после каждого изменения
5. Преждевременная оптимизация — корень зла
