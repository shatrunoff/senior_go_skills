# Context в конкурентности

## Основное назначение

1. **Отмена** — graceful shutdown горутин
2. **Таймауты** — ограничение времени операций
3. **Передача данных** — request-scoped values

## Создание

```go
// Корневой контекст
ctx := context.Background()

// С отменой
ctx, cancel := context.WithCancel(parent)
defer cancel()

// С таймаутом
ctx, cancel := context.WithTimeout(parent, 5*time.Second)
defer cancel()

// С дедлайном
ctx, cancel := context.WithDeadline(parent, deadline)
defer cancel()
```

## Проверка отмены в горутине

```go
func worker(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()  // Canceled или DeadlineExceeded
        default:
            // работа
        }
    }
}
```

## Передача в горутины

```go
func process(ctx context.Context, data []Item) error {
    g, ctx := errgroup.WithContext(ctx)
    
    for _, item := range data {
        item := item
        g.Go(func() error {
            return processItem(ctx, item)
        })
    }
    
    return g.Wait()
}
```

## Каскадная отмена

```go
parent, parentCancel := context.WithCancel(context.Background())
child, childCancel := context.WithCancel(parent)

parentCancel()  // отменяет и parent, и child
// childCancel() отменит только child
```

## Таймаут на операцию

```go
func fetchWithTimeout(url string) ([]byte, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err  // включая context.DeadlineExceeded
    }
    defer resp.Body.Close()
    
    return io.ReadAll(resp.Body)
}
```

## Context в select

```go
func doWork(ctx context.Context, input <-chan int) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case v, ok := <-input:
            if !ok {
                return nil
            }
            process(v)
        }
    }
}
```

## Graceful Shutdown

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())
    
    // Обработка сигналов
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
    
    go func() {
        <-sigCh
        cancel()  // отменяем все операции
    }()
    
    if err := run(ctx); err != nil && err != context.Canceled {
        log.Fatal(err)
    }
}
```

## context.AfterFunc (Go 1.21+)

```go
ctx, cancel := context.WithCancel(context.Background())

stop := context.AfterFunc(ctx, func() {
    cleanup()  // выполнится при отмене ctx
})

// stop() — отменить callback если не нужен
```

## Senior Tips

1. Всегда вызывай `cancel()` — даже если контекст истёк
2. Первый параметр функции: `func Foo(ctx context.Context, ...)`
3. Не храни context в структурах
4. Проверяй `ctx.Done()` в долгих операциях
5. `context.TODO()` — placeholder, не для production

```go
// ❌ Плохо
type Service struct {
    ctx context.Context  // не храни!
}

// ✅ Хорошо
func (s *Service) Do(ctx context.Context) error {
    // используй ctx
}
```
