# time — Время и таймеры

## Текущее время

```go
now := time.Now()              // локальное время
now.UTC()                      // UTC
now.Unix()                     // Unix timestamp (секунды)
now.UnixMilli()                // миллисекунды
now.UnixNano()                 // наносекунды
```

## Создание времени

```go
t := time.Date(2024, time.January, 15, 10, 30, 0, 0, time.UTC)
t := time.Unix(1705315800, 0)  // из Unix timestamp
```

## Компоненты времени

```go
t.Year()
t.Month()      // time.January, time.February, ...
t.Day()
t.Hour()
t.Minute()
t.Second()
t.Nanosecond()
t.Weekday()    // time.Sunday, time.Monday, ...
t.YearDay()    // день года (1-366)
```

## Арифметика

```go
// Добавление
t.Add(2 * time.Hour)
t.AddDate(1, 2, 3)  // +1 год, +2 месяца, +3 дня

// Разница
duration := t2.Sub(t1)  // time.Duration
time.Since(t)           // time.Now().Sub(t)
time.Until(t)           // t.Sub(time.Now())
```

## time.Duration

```go
d := 2*time.Hour + 30*time.Minute

d.Hours()        // float64
d.Minutes()
d.Seconds()
d.Milliseconds() // int64
d.Nanoseconds()

// Парсинг
d, err := time.ParseDuration("1h30m")
```

## Форматирование и парсинг

```go
// Магическая дата: Mon Jan 2 15:04:05 MST 2006
// 1 2 3 4 5 6 7

t.Format("2006-01-02")                    // "2024-01-15"
t.Format("02.01.2006 15:04:05")           // "15.01.2024 10:30:00"
t.Format(time.RFC3339)                    // "2024-01-15T10:30:00Z"

// Парсинг
t, err := time.Parse("2006-01-02", "2024-01-15")
t, err := time.ParseInLocation("2006-01-02", "2024-01-15", time.Local)
```

## Предопределённые форматы

```go
time.RFC3339      // "2006-01-02T15:04:05Z07:00"
time.RFC3339Nano  // с наносекундами
time.RFC1123      // "Mon, 02 Jan 2006 15:04:05 MST"
time.Kitchen      // "3:04PM"
time.DateTime     // "2006-01-02 15:04:05" (Go 1.20+)
time.DateOnly     // "2006-01-02" (Go 1.20+)
time.TimeOnly     // "15:04:05" (Go 1.20+)
```

## Сравнение

```go
t1.Before(t2)
t1.After(t2)
t1.Equal(t2)     // учитывает timezone!
t.IsZero()       // нулевое время?
```

## Таймеры и тикеры

```go
// Одноразовый таймер
timer := time.NewTimer(5 * time.Second)
<-timer.C  // блокирует до срабатывания
timer.Stop()
timer.Reset(10 * time.Second)

// Простой sleep
time.Sleep(time.Second)

// После таймаута
<-time.After(5 * time.Second)

// Периодический тикер
ticker := time.NewTicker(time.Second)
defer ticker.Stop()
for t := range ticker.C {
    fmt.Println("tick", t)
}
```

## Таймауты

```go
select {
case result := <-ch:
    // получили результат
case <-time.After(5 * time.Second):
    // таймаут
}
```

## Timezone

```go
loc, err := time.LoadLocation("Europe/Moscow")
t := time.Now().In(loc)

// Фиксированная зона
loc := time.FixedZone("MSK", 3*60*60)
```

## Senior Tips

1. Храни время в UTC, конвертируй при отображении
2. `time.After` создаёт горутину — не используй в цикле
3. Для JSON используй `time.RFC3339`
4. `Equal()` сравнивает момент времени, не представление
5. `time.Ticker` нужно останавливать через `Stop()`

```go
// ❌ Плохо — утечка таймеров
for {
    select {
    case <-time.After(time.Second):  // новый таймер каждую итерацию!
    }
}

// ✅ Хорошо
ticker := time.NewTicker(time.Second)
defer ticker.Stop()
for range ticker.C {
    // ...
}
```
