# Rate Limiting

## Алгоритмы

### Token Bucket

```go
type TokenBucket struct {
    capacity   int64
    tokens     int64
    refillRate int64  // tokens per second
    lastRefill time.Time
    mu         sync.Mutex
}

func NewTokenBucket(capacity, refillRate int64) *TokenBucket {
    return &TokenBucket{
        capacity:   capacity,
        tokens:     capacity,
        refillRate: refillRate,
        lastRefill: time.Now(),
    }
}

func (tb *TokenBucket) Allow() bool {
    tb.mu.Lock()
    defer tb.mu.Unlock()
    
    // Refill tokens
    now := time.Now()
    elapsed := now.Sub(tb.lastRefill).Seconds()
    tb.tokens += int64(elapsed * float64(tb.refillRate))
    if tb.tokens > tb.capacity {
        tb.tokens = tb.capacity
    }
    tb.lastRefill = now
    
    // Check
    if tb.tokens > 0 {
        tb.tokens--
        return true
    }
    return false
}
```

### Sliding Window

```go
type SlidingWindow struct {
    limit    int
    window   time.Duration
    requests map[string][]time.Time
    mu       sync.Mutex
}

func (sw *SlidingWindow) Allow(key string) bool {
    sw.mu.Lock()
    defer sw.mu.Unlock()
    
    now := time.Now()
    windowStart := now.Add(-sw.window)
    
    // Удалить старые
    var valid []time.Time
    for _, t := range sw.requests[key] {
        if t.After(windowStart) {
            valid = append(valid, t)
        }
    }
    
    if len(valid) >= sw.limit {
        sw.requests[key] = valid
        return false
    }
    
    sw.requests[key] = append(valid, now)
    return true
}
```

### Fixed Window Counter

```go
type FixedWindow struct {
    limit    int
    window   time.Duration
    counters map[string]*windowCounter
    mu       sync.Mutex
}

type windowCounter struct {
    count     int
    windowEnd time.Time
}

func (fw *FixedWindow) Allow(key string) bool {
    fw.mu.Lock()
    defer fw.mu.Unlock()
    
    now := time.Now()
    counter, exists := fw.counters[key]
    
    if !exists || now.After(counter.windowEnd) {
        fw.counters[key] = &windowCounter{
            count:     1,
            windowEnd: now.Add(fw.window),
        }
        return true
    }
    
    if counter.count >= fw.limit {
        return false
    }
    
    counter.count++
    return true
}
```

## Redis Rate Limiter

```go
type RedisRateLimiter struct {
    client *redis.Client
    limit  int
    window time.Duration
}

func (rl *RedisRateLimiter) Allow(ctx context.Context, key string) (bool, error) {
    pipe := rl.client.Pipeline()
    
    now := time.Now().UnixNano()
    windowStart := now - int64(rl.window)
    
    // Удалить старые записи
    pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))
    
    // Подсчитать текущие
    countCmd := pipe.ZCard(ctx, key)
    
    // Добавить новый запрос
    pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
    
    // Установить TTL
    pipe.Expire(ctx, key, rl.window)
    
    _, err := pipe.Exec(ctx)
    if err != nil {
        return false, err
    }
    
    return countCmd.Val() < int64(rl.limit), nil
}
```

## HTTP Middleware

```go
func RateLimitMiddleware(limiter RateLimiter) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            key := getClientKey(r)  // IP или API key
            
            allowed, remaining, resetAt := limiter.Check(key)
            
            // Headers
            w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", limiter.Limit()))
            w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
            w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", resetAt.Unix()))
            
            if !allowed {
                w.Header().Set("Retry-After", fmt.Sprintf("%d", int(time.Until(resetAt).Seconds())))
                http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}

func getClientKey(r *http.Request) string {
    // По API key
    if key := r.Header.Get("X-API-Key"); key != "" {
        return "api:" + key
    }
    
    // По IP
    ip := r.Header.Get("X-Forwarded-For")
    if ip == "" {
        ip = r.Header.Get("X-Real-IP")
    }
    if ip == "" {
        ip, _, _ = net.SplitHostPort(r.RemoteAddr)
    }
    
    return "ip:" + ip
}
```

## Разные лимиты для разных endpoints

```go
type RateLimitConfig struct {
    Default    Rate
    Endpoints  map[string]Rate
    ByAPIKey   map[string]Rate  // premium users
}

type Rate struct {
    Limit  int
    Window time.Duration
}

func (c *RateLimitConfig) GetRate(endpoint, apiKey string) Rate {
    // Premium user
    if rate, ok := c.ByAPIKey[apiKey]; ok {
        return rate
    }
    
    // Specific endpoint
    if rate, ok := c.Endpoints[endpoint]; ok {
        return rate
    }
    
    return c.Default
}
```

```go
config := &RateLimitConfig{
    Default: Rate{Limit: 100, Window: time.Minute},
    Endpoints: map[string]Rate{
        "POST /api/v1/orders": {Limit: 10, Window: time.Minute},
        "POST /api/v1/auth":   {Limit: 5, Window: time.Minute},
    },
    ByAPIKey: map[string]Rate{
        "premium-key-123": {Limit: 1000, Window: time.Minute},
    },
}
```

## gRPC Rate Limiting

```go
func RateLimitInterceptor(limiter RateLimiter) grpc.UnaryServerInterceptor {
    return func(
        ctx context.Context,
        req interface{},
        info *grpc.UnaryServerInfo,
        handler grpc.UnaryHandler,
    ) (interface{}, error) {
        md, _ := metadata.FromIncomingContext(ctx)
        key := getKeyFromMetadata(md)
        
        if !limiter.Allow(key) {
            return nil, status.Error(codes.ResourceExhausted, "rate limit exceeded")
        }
        
        return handler(ctx, req)
    }
}
```

## Response Headers

```
HTTP/1.1 200 OK
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1640000000

HTTP/1.1 429 Too Many Requests
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 0
X-RateLimit-Reset: 1640000000
Retry-After: 30
```

## Senior Tips

1. Token Bucket — для burst traffic
2. Sliding Window — точнее, но дороже
3. Redis для distributed rate limiting
4. Разные лимиты для разных endpoints
5. Возвращай Retry-After header
6. Логируй rate limit events для анализа
7. Graceful degradation — не блокируй полностью
