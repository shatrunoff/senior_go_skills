# errgroup — Группы горутин с ошибками

## Импорт

```go
import "golang.org/x/sync/errgroup"
```

## Базовое использование

```go
g := new(errgroup.Group)

for _, url := range urls {
    url := url  // capture
    g.Go(func() error {
        return fetch(url)
    })
}

if err := g.Wait(); err != nil {
    // первая ошибка из любой горутины
}
```

## С context (отмена при ошибке)

```go
g, ctx := errgroup.WithContext(context.Background())

for _, url := range urls {
    url := url
    g.Go(func() error {
        req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
        _, err := http.DefaultClient.Do(req)
        return err
    })
}

// При первой ошибке ctx отменяется
// Остальные горутины получат отмену через ctx
if err := g.Wait(); err != nil {
    log.Println(err)
}
```

## Ограничение параллелизма

```go
g := new(errgroup.Group)
g.SetLimit(10)  // максимум 10 горутин одновременно

for _, item := range items {
    item := item
    g.Go(func() error {
        return process(item)
    })
}

g.Wait()
```

## TryGo — неблокирующий запуск

```go
g := new(errgroup.Group)
g.SetLimit(5)

for _, item := range items {
    item := item
    if !g.TryGo(func() error {
        return process(item)
    }) {
        // лимит достигнут, обработать синхронно или пропустить
        process(item)
    }
}

g.Wait()
```

## Сбор результатов

```go
g, ctx := errgroup.WithContext(context.Background())
results := make([]Result, len(items))

for i, item := range items {
    i, item := i, item
    g.Go(func() error {
        res, err := process(ctx, item)
        if err != nil {
            return err
        }
        results[i] = res  // безопасно — каждая горутина пишет в свой индекс
        return nil
    })
}

if err := g.Wait(); err != nil {
    return nil, err
}
return results, nil
```

## Сравнение с WaitGroup

| WaitGroup | errgroup |
|-----------|----------|
| Только ожидание | Ожидание + ошибки |
| Ручной Add/Done | Автоматический |
| Нет отмены | Отмена через context |
| Нет лимита | SetLimit |

## Паттерн: параллельная валидация

```go
func validate(ctx context.Context, data Data) error {
    g, ctx := errgroup.WithContext(ctx)
    
    g.Go(func() error {
        return validateField1(ctx, data.Field1)
    })
    g.Go(func() error {
        return validateField2(ctx, data.Field2)
    })
    g.Go(func() error {
        return validateField3(ctx, data.Field3)
    })
    
    return g.Wait()  // первая ошибка или nil
}
```

## Паттерн: параллельный fetch

```go
func fetchAll(ctx context.Context, urls []string) ([][]byte, error) {
    g, ctx := errgroup.WithContext(ctx)
    g.SetLimit(10)
    
    results := make([][]byte, len(urls))
    
    for i, url := range urls {
        i, url := i, url
        g.Go(func() error {
            data, err := fetchURL(ctx, url)
            if err != nil {
                return fmt.Errorf("fetch %s: %w", url, err)
            }
            results[i] = data
            return nil
        })
    }
    
    if err := g.Wait(); err != nil {
        return nil, err
    }
    return results, nil
}
```

## Senior Tips

1. `errgroup.WithContext` — отмена при первой ошибке
2. `SetLimit` — встроенный semaphore
3. Возвращается только первая ошибка
4. Для сбора всех ошибок используй свою обёртку
5. Безопасно писать в разные индексы slice без mutex

```go
// Сбор всех ошибок
type multiError struct {
    mu   sync.Mutex
    errs []error
}

func (m *multiError) add(err error) {
    m.mu.Lock()
    m.errs = append(m.errs, err)
    m.mu.Unlock()
}
```
