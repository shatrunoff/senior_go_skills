# Escape Analysis

Компилятор решает: stack или heap.

## Как проверить

```bash
go build -gcflags="-m" main.go      # базовый
go build -gcflags="-m -m" main.go   # подробный
```

## Причины escape в heap

### 1. Возврат указателя

```go
func escape() *int {
    x := 42
    return &x  // escapes to heap
}
```

### 2. Присвоение указателю вне функции

```go
var global *int

func escape() {
    x := 42
    global = &x  // escapes
}
```

### 3. Отправка указателя в канал

```go
func escape(ch chan *int) {
    x := 42
    ch <- &x  // escapes
}
```

### 4. Сохранение в slice указателей

```go
func escape() {
    x := 42
    slice := []*int{&x}  // x escapes
}
```

### 5. Интерфейс (часто)

```go
func escape() {
    x := 42
    var i interface{} = x  // x escapes (копия в heap)
}
```

### 6. Замыкание захватывает по ссылке

```go
func escape() func() int {
    x := 42
    return func() int {
        return x  // x escapes
    }
}
```

### 7. Слишком большой объект

```go
func escape() {
    x := make([]byte, 64*1024)  // >32KB — heap
}
```

### 8. Размер неизвестен компилятору

```go
func escape(n int) {
    x := make([]byte, n)  // n неизвестен — heap
}
```

## Что НЕ убегает

```go
func noEscape() {
    x := 42           // stack
    y := &x           // y на stack, указывает на stack
    _ = *y
    
    arr := [100]int{} // stack (размер известен)
    
    s := make([]int, 10)  // может остаться на stack
}
```

## Как избежать escape

### Передавай значение, не указатель

```go
// ❌ Может вызвать escape
func process(data *Data) { ... }

// ✅ Копия на стеке
func process(data Data) { ... }
```

### Используй массивы вместо slice где возможно

```go
// ❌ Может escape
buf := make([]byte, 64)

// ✅ На стеке
var buf [64]byte
```

### Переиспользуй буферы

```go
// ❌ Новая аллокация каждый раз
func process() {
    buf := make([]byte, 1024)
    // ...
}

// ✅ sync.Pool
var bufPool = sync.Pool{
    New: func() any { return make([]byte, 1024) },
}

func process() {
    buf := bufPool.Get().([]byte)
    defer bufPool.Put(buf)
    // ...
}
```

### Передавай slice в функцию

```go
// ❌ Аллокация внутри
func read() []byte {
    buf := make([]byte, 1024)
    // ...
    return buf
}

// ✅ Вызывающий контролирует память
func read(buf []byte) int {
    // ...
    return n
}
```

## Senior Tips

1. `-gcflags="-m"` — твой друг
2. Escape ≠ плохо, просто дороже
3. Интерфейсы часто вызывают escape
4. Маленькие структуры передавай по значению
5. Большие структуры (>64 байт) — по указателю эффективнее
