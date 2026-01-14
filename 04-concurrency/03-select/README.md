# Select — Мультиплексирование каналов

## Базовый select

```go
select {
case v := <-ch1:
    fmt.Println("received from ch1:", v)
case ch2 <- value:
    fmt.Println("sent to ch2")
case v, ok := <-ch3:
    if !ok {
        fmt.Println("ch3 closed")
    }
}
```

## Поведение select

- Блокируется пока один из case не готов
- Если несколько готовы — выбирает случайный
- Выполняет только один case за раз

## default — неблокирующий select

```go
select {
case v := <-ch:
    process(v)
default:
    // выполняется если ch не готов
    fmt.Println("no data available")
}
```

## Паттерн: неблокирующая отправка

```go
select {
case ch <- value:
    // отправлено
default:
    // канал полон, пропускаем
}
```

## Паттерн: таймаут

```go
select {
case result := <-ch:
    return result, nil
case <-time.After(5 * time.Second):
    return nil, errors.New("timeout")
}
```

## Паттерн: отмена через context

```go
select {
case result := <-ch:
    return result, nil
case <-ctx.Done():
    return nil, ctx.Err()
}
```

## Паттерн: приоритетный select

```go
// Сначала проверяем высокоприоритетный канал
select {
case v := <-highPriority:
    return v
default:
}

// Потом оба
select {
case v := <-highPriority:
    return v
case v := <-lowPriority:
    return v
}
```

## Паттерн: heartbeat/tick

```go
ticker := time.NewTicker(time.Second)
defer ticker.Stop()

for {
    select {
    case <-ticker.C:
        sendHeartbeat()
    case <-done:
        return
    }
}
```

## Динамическое отключение case через nil

```go
var ch1, ch2 <-chan int = source1, source2

for ch1 != nil || ch2 != nil {
    select {
    case v, ok := <-ch1:
        if !ok {
            ch1 = nil  // отключаем этот case
            continue
        }
        process(v)
    case v, ok := <-ch2:
        if !ok {
            ch2 = nil
            continue
        }
        process(v)
    }
}
```

## Пустой select — блокировка навсегда

```go
select {}  // блокирует горутину навсегда
// Используется в main() для серверов
```

## for-select loop

```go
for {
    select {
    case v := <-input:
        output <- process(v)
    case <-done:
        return
    }
}
```

## reflect.Select — динамический select

```go
cases := []reflect.SelectCase{
    {Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ch1)},
    {Dir: reflect.SelectRecv, Chan: reflect.ValueOf(ch2)},
}

chosen, value, ok := reflect.Select(cases)
```

## Senior Tips

1. `time.After` создаёт горутину — не используй в цикле
2. nil канал в select = case игнорируется
3. default делает select неблокирующим
4. Случайный выбор при нескольких готовых — для fairness
5. Всегда имей способ выхода из for-select (done канал или context)

```go
// ❌ Плохо — утечка таймеров
for {
    select {
    case v := <-ch:
        process(v)
    case <-time.After(time.Second):  // новый таймер каждую итерацию!
        timeout()
    }
}

// ✅ Хорошо — переиспользуем таймер
timer := time.NewTimer(time.Second)
defer timer.Stop()

for {
    select {
    case v := <-ch:
        if !timer.Stop() {
            <-timer.C
        }
        timer.Reset(time.Second)
        process(v)
    case <-timer.C:
        timeout()
        timer.Reset(time.Second)
    }
}
```
