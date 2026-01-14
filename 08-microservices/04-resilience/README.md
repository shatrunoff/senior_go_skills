# Resilience (Отказоустойчивость)

## Circuit Breaker

Предотвращает каскадные падения.

```
     Closed ──────► Open
        ▲            │
        │            │ timeout
        │            ▼
        └────── Half-Open
```

```go
type CircuitBreaker struct {
    mu          sync.Mutex
    state       State
    failures    int
    threshold   int
    timeout     time.Duration
    lastFailure time.Time
}

type State int

const (
    Closed State = iota
    Open
    HalfOpen
)

func (cb *CircuitBreaker) Execute(fn func() error) error {
    cb.mu.Lock()
    
    if cb.state == Open {
        if time.Since(cb.lastFailure) > cb.timeout {
            cb.state = HalfOpen
        } else {
            cb.mu.Unlock()
            return ErrCircuitOpen
        }
    }
    cb.mu.Unlock()
    
    err := fn()
    
    cb.mu.Lock()
    defer cb.mu.Unlock()
    
    if err != nil {
        cb.failures++
        cb.lastFailure = time.Now()
        if cb.failures >= cb.threshold {
            cb.state = Open
        }
        return err
    }
    
    cb.failures = 0
    cb.state = Closed
    return nil
}
```

### С библиотекой sony/gobreaker

```go
import "github.com/sony/gobreaker"

cb := gobreaker.NewCircuitBreaker(gobreaker.Settings{
    Name:        "user-service",
    MaxRequests: 3,                // в HalfOpen
    Interval:    10 * time.Second, // сброс счётчика
    Timeout:     30 * time.Second, // Open → HalfOpen
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        return counts.ConsecutiveFailures > 5
    },
})

result, err := cb.Execute(func() (interface{}, error) {
    return client.GetUser(ctx, id)
})
```

## Retry с Exponential Backoff

```go
func Retry(ctx context.Context, maxAttempts int, fn func() error) error {
    var err error
    
    for attempt := 0; attempt < maxAttempts; attempt++ {
        err = fn()
        if err == nil {
            return nil
        }
        
        // Не ретраим некоторые ошибки
        if !isRetryable(err) {
            return err
        }
        
        // Exponential backoff с jitter
        backoff := time.Duration(1<<attempt) * 100 * time.Millisecond
        jitter := time.Duration(rand.Int63n(int64(backoff / 2)))
        sleep := backoff + jitter
        
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-time.After(sleep):
        }
    }
    
    return err
}

func isRetryable(err error) bool {
    // Не ретраим 4xx ошибки
    var httpErr *HTTPError
    if errors.As(err, &httpErr) {
        return httpErr.StatusCode >= 500
    }
    return true
}
```

## Timeout

```go
func (c *Client) GetUser(ctx context.Context, id string) (*User, error) {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    
    req, _ := http.NewRequestWithContext(ctx, "GET", c.url+"/users/"+id, nil)
    
    resp, err := c.httpClient.Do(req)
    if err != nil {
        if ctx.Err() == context.DeadlineExceeded {
            return nil, ErrTimeout
        }
        return nil, err
    }
    // ...
}
```

## Bulkhead (Изоляция)

Ограничение параллельных запросов к сервису.

```go
type Bulkhead struct {
    sem chan struct{}
}

func NewBulkhead(maxConcurrent int) *Bulkhead {
    return &Bulkhead{
        sem: make(chan struct{}, maxConcurrent),
    }
}

func (b *Bulkhead) Execute(ctx context.Context, fn func() error) error {
    select {
    case b.sem <- struct{}{}:
        defer func() { <-b.sem }()
        return fn()
    case <-ctx.Done():
        return ctx.Err()
    default:
        return ErrBulkheadFull
    }
}
```

## Fallback

```go
func (c *Client) GetUser(ctx context.Context, id string) (*User, error) {
    user, err := c.primaryClient.GetUser(ctx, id)
    if err != nil {
        // Fallback to cache
        if cached, ok := c.cache.Get(id); ok {
            return cached, nil
        }
        
        // Fallback to default
        return &User{ID: id, Name: "Unknown"}, nil
    }
    
    c.cache.Set(id, user)
    return user, nil
}
```

## Комбинирование паттернов

```go
type ResilientClient struct {
    client  *http.Client
    cb      *gobreaker.CircuitBreaker
    bulkhead *Bulkhead
}

func (c *ResilientClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
    // Timeout
    ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
    defer cancel()
    
    // Bulkhead
    err := c.bulkhead.Execute(ctx, func() error {
        // Circuit Breaker
        _, err := c.cb.Execute(func() (interface{}, error) {
            // Retry
            return nil, Retry(ctx, 3, func() error {
                resp, err := c.client.Do(req.WithContext(ctx))
                if err != nil {
                    return err
                }
                if resp.StatusCode >= 500 {
                    return &HTTPError{StatusCode: resp.StatusCode}
                }
                return nil
            })
        })
        return err
    })
    
    return nil, err
}
```

## gRPC Interceptor

```go
func RetryInterceptor(maxAttempts int) grpc.UnaryClientInterceptor {
    return func(
        ctx context.Context,
        method string,
        req, reply interface{},
        cc *grpc.ClientConn,
        invoker grpc.UnaryInvoker,
        opts ...grpc.CallOption,
    ) error {
        var err error
        for i := 0; i < maxAttempts; i++ {
            err = invoker(ctx, method, req, reply, cc, opts...)
            if err == nil {
                return nil
            }
            
            st, ok := status.FromError(err)
            if !ok || !isRetryableCode(st.Code()) {
                return err
            }
            
            time.Sleep(time.Duration(1<<i) * 100 * time.Millisecond)
        }
        return err
    }
}

func isRetryableCode(code codes.Code) bool {
    switch code {
    case codes.Unavailable, codes.ResourceExhausted, codes.Aborted:
        return true
    }
    return false
}
```

## Senior Tips

1. Circuit Breaker для внешних зависимостей
2. Timeout на каждый внешний вызов
3. Retry только для idempotent операций
4. Bulkhead для изоляции критичных сервисов
5. Fallback для graceful degradation
6. Мониторинг состояния circuit breaker
