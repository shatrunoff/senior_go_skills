# Channels — Коммуникация между горутинами

## Создание каналов

```go
ch := make(chan int)      // небуферизованный
ch := make(chan int, 10)  // буферизованный (ёмкость 10)

var ch chan int           // nil канал (блокирует навсегда)
```

## Отправка и получение

```go
ch <- value   // отправить
value := <-ch // получить
value, ok := <-ch  // ok=false если канал закрыт и пуст
```

## Небуферизованный канал

Синхронная передача — отправитель блокируется до получения.

```go
ch := make(chan int)

go func() {
    ch <- 42  // блокируется пока кто-то не прочитает
}()

value := <-ch  // разблокирует отправителя
```

## Буферизованный канал

Асинхронная передача — блокировка только при полном/пустом буфере.

```go
ch := make(chan int, 2)

ch <- 1  // не блокирует
ch <- 2  // не блокирует
ch <- 3  // БЛОКИРУЕТ — буфер полон

len(ch)  // количество элементов в буфере
cap(ch)  // ёмкость буфера
```

## Закрытие канала

```go
close(ch)

// После закрытия:
ch <- value    // panic!
value := <-ch  // возвращает zero value
value, ok := <-ch  // ok=false

// Идиома: range по каналу
for value := range ch {
    // читает пока канал не закрыт
}
```

## Направленные каналы

```go
func producer(out chan<- int) {  // только отправка
    out <- 42
}

func consumer(in <-chan int) {   // только получение
    value := <-in
}

// Конвертация
ch := make(chan int)
var sendOnly chan<- int = ch
var recvOnly <-chan int = ch
```

## Паттерн: сигнальный канал

```go
done := make(chan struct{})  // пустая структура — 0 байт

go func() {
    // работа
    close(done)  // сигнал завершения
}()

<-done  // ждём сигнала
```

## Паттерн: передача владения

```go
func generator() <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        for i := 0; i < 10; i++ {
            ch <- i
        }
    }()
    return ch  // передаём владение вызывающему
}

for v := range generator() {
    fmt.Println(v)
}
```

## nil канал

```go
var ch chan int  // nil

ch <- 1   // блокирует навсегда
<-ch      // блокирует навсегда
close(ch) // panic!

// Полезно в select для отключения case
```

## Операции и их поведение

| Операция | nil | open | closed |
|----------|-----|------|--------|
| `<-ch` | block | ok/block | zero, false |
| `ch<-` | block | ok/block | panic |
| `close` | panic | ok | panic |

## Senior Tips

1. Закрывает канал только отправитель (никогда получатель)
2. Не закрывай канал если есть несколько отправителей
3. `chan struct{}` для сигналов — экономит память
4. Буферизованный канал = очередь с ограниченным размером
5. nil канал полезен для динамического отключения в select

```go
// ❌ Плохо — получатель закрывает
func consumer(ch chan int) {
    for v := range ch {
        process(v)
    }
    close(ch)  // опасно!
}

// ✅ Хорошо — отправитель закрывает
func producer(ch chan int) {
    defer close(ch)
    for _, v := range data {
        ch <- v
    }
}
```
