# context — Контекст и отмена

## Зачем нужен context

1. **Отмена операций** — graceful shutdown, таймауты
2. **Передача данных** — request-scoped values (trace ID, user ID)
3. **Дедлайны** — ограничение времени выполнения

## Создание контекста

```go
// Пустой контекст (корень дерева)
ctx := context.Background()  // для main, init, тестов
ctx := context.TODO()        // placeholder, когда не знаешь какой использовать

// С отменой
ctx, cancel := context.WithCancel(parent)
defer cancel()  // ВСЕГДА вызывай cancel!

// С таймаутом
ctx, cancel := context.WithTimeout(parent, 5*time.Second)
defer cancel()

// С дедлайном
ctx, cancel := context.WithDeadline(parent, time.Now().Add(5*time.Second))
defer cancel()

// Со значением
ctx := context.WithValue(parent, key, value)
```

## Проверка отмены

```go
select {
case <-ctx.Done():
    return ctx.Err()  // context.Canceled или context.DeadlineExceeded
default:
    // продолжаем работу
}

// Или проверка ошибки
if ctx.Err() != nil {
    return ctx.Err()
}
```

## Паттерн использования

```go
func DoWork(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
            // делаем часть работы
        }
    }
}

// Вызов
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

if err := DoWork(ctx); err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        log.Println("timeout")
    }
}
```

## context.WithValue — передача данных

```go
// Определи свой тип ключа (избегай коллизий)
type ctxKey string
const userIDKey ctxKey = "userID"

// Установка
ctx := context.WithValue(parent, userIDKey, "user-123")

// Получение
if userID, ok := ctx.Value(userIDKey).(string); ok {
    fmt.Println(userID)
}
```

## Go 1.21+ context.WithoutCancel

```go
// Создать контекст без отмены (для cleanup операций)
ctx := context.WithoutCancel(parent)
```

## Go 1.21+ context.AfterFunc

```go
// Выполнить функцию после отмены контекста
stop := context.AfterFunc(ctx, func() {
    cleanup()
})
// stop() — отменить callback если не нужен
```

## Правила работы с context

1. **Первый параметр функции** — `func DoSomething(ctx context.Context, ...)`
2. **Не храни в структурах** — передавай явно
3. **Не передавай nil** — используй `context.TODO()`
4. **Всегда вызывай cancel** — иначе утечка горутин
5. **WithValue только для request-scoped данных** — не для опциональных параметров

## Senior Tips

```go
// ❌ Плохо — context в структуре
type Service struct {
    ctx context.Context
}

// ✅ Хорошо — context в методе
func (s *Service) Do(ctx context.Context) error

// ❌ Плохо — бизнес-логика в context
ctx = context.WithValue(ctx, "config", config)

// ✅ Хорошо — только request-scoped
ctx = context.WithValue(ctx, traceIDKey, traceID)
```
