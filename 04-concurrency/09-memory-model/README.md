# Go Memory Model

## Happens-Before

Отношение "происходит до" определяет видимость записей между горутинами.

Если событие A happens-before B, то запись в A видна чтению в B.

## Гарантии синхронизации

### 1. Внутри одной горутины

Все операции упорядочены как в коде.

```go
x = 1
y = 2
// x = 1 happens-before y = 2
```

### 2. Инициализация пакета

```go
var a = compute()  // init happens-before main
func main() {
    use(a)  // видит результат compute()
}
```

### 3. Создание горутины

`go` statement happens-before начало горутины.

```go
x = 1
go func() {
    print(x)  // гарантированно видит 1
}()
```

### 4. Каналы

Отправка happens-before завершение получения.

```go
var x int
ch := make(chan struct{})

go func() {
    x = 1
    ch <- struct{}{}  // отправка
}()

<-ch          // получение
print(x)      // гарантированно 1
```

Закрытие канала happens-before получение нуля.

```go
close(ch)     // happens-before
<-ch          // получает zero value
```

### 5. Mutex

`Unlock()` happens-before следующий `Lock()`.

```go
var mu sync.Mutex
var x int

go func() {
    mu.Lock()
    x = 1
    mu.Unlock()  // happens-before
}()

mu.Lock()        // следующий Lock
print(x)         // гарантированно 1
mu.Unlock()
```

### 6. sync.Once

`once.Do(f)` happens-before возврат любого `once.Do`.

```go
var once sync.Once
var x int

once.Do(func() { x = 1 })  // happens-before
once.Do(func() { x = 2 })  // не выполнится
print(x)                    // гарантированно 1
```

### 7. atomic

`atomic.Store` happens-before `atomic.Load` того же значения.

```go
var x atomic.Int64

go func() {
    x.Store(1)  // happens-before
}()

for x.Load() != 1 {  // Load видит Store
    runtime.Gosched()
}
```

## Что НЕ гарантировано

### Без синхронизации — нет гарантий

```go
var x, y int

go func() {
    x = 1
    y = 1
}()

go func() {
    if y == 1 {
        print(x)  // может быть 0 или 1!
    }
}()
```

### Компилятор может переупорядочить

```go
x = 1
y = 2
// Компилятор может выполнить как y = 2; x = 1
// если нет зависимости
```

### CPU может переупорядочить

Даже если компилятор не переупорядочил, CPU может.

## Правильные паттерны

### Сигнализация через канал

```go
done := make(chan struct{})

go func() {
    // работа
    close(done)
}()

<-done  // гарантированно видим результаты работы
```

### Защита данных mutex

```go
var mu sync.Mutex
var data Data

func write(d Data) {
    mu.Lock()
    data = d
    mu.Unlock()
}

func read() Data {
    mu.Lock()
    d := data
    mu.Unlock()
    return d
}
```

### Atomic для простых значений

```go
var ready atomic.Bool
var data Data

go func() {
    data = prepare()
    ready.Store(true)
}()

for !ready.Load() {
    time.Sleep(time.Millisecond)
}
use(data)  // безопасно
```

## Senior Tips

1. Без явной синхронизации — нет гарантий видимости
2. "Работает" ≠ "корректно" — гонки могут проявляться редко
3. Используй `-race` для поиска проблем
4. Каналы и mutex — основные инструменты синхронизации
5. Не полагайся на порядок выполнения горутин

```go
// ❌ Плохо — нет гарантий
var ready bool
var data string

go func() {
    data = "hello"
    ready = true
}()

for !ready {}
print(data)  // может быть пустым!

// ✅ Хорошо — явная синхронизация
var ready atomic.Bool
var data atomic.Pointer[string]

go func() {
    s := "hello"
    data.Store(&s)
    ready.Store(true)
}()

for !ready.Load() {}
print(*data.Load())
```
