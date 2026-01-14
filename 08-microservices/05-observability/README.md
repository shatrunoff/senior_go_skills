# Observability

## Три столпа

1. **Logs** — что произошло
2. **Metrics** — сколько/как часто
3. **Traces** — путь запроса

## Structured Logging

```go
import "log/slog"

logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

logger.Info("user created",
    slog.String("user_id", user.ID),
    slog.String("email", user.Email),
    slog.String("trace_id", traceID),
)
```

```json
{
    "time": "2024-01-15T10:30:00Z",
    "level": "INFO",
    "msg": "user created",
    "user_id": "123",
    "email": "user@example.com",
    "trace_id": "abc123"
}
```

### Middleware

```go
func LoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
            
            defer func() {
                logger.Info("request",
                    slog.String("method", r.Method),
                    slog.String("path", r.URL.Path),
                    slog.Int("status", ww.Status()),
                    slog.Duration("duration", time.Since(start)),
                    slog.String("trace_id", getTraceID(r.Context())),
                )
            }()
            
            next.ServeHTTP(ww, r)
        })
    }
}
```

## Metrics (Prometheus)

```go
import "github.com/prometheus/client_golang/prometheus"

var (
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total HTTP requests",
        },
        []string{"method", "path", "status"},
    )
    
    httpRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "path"},
    )
)

func init() {
    prometheus.MustRegister(httpRequestsTotal, httpRequestDuration)
}
```

### Middleware

```go
func MetricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
        
        defer func() {
            httpRequestsTotal.WithLabelValues(
                r.Method, r.URL.Path, strconv.Itoa(ww.Status()),
            ).Inc()
            
            httpRequestDuration.WithLabelValues(
                r.Method, r.URL.Path,
            ).Observe(time.Since(start).Seconds())
        }()
        
        next.ServeHTTP(ww, r)
    })
}
```

### Endpoint

```go
import "github.com/prometheus/client_golang/prometheus/promhttp"

r.Handle("/metrics", promhttp.Handler())
```

## Distributed Tracing (OpenTelemetry)

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/jaeger"
    "go.opentelemetry.io/otel/sdk/trace"
)

func initTracer() func() {
    exporter, _ := jaeger.New(jaeger.WithCollectorEndpoint(
        jaeger.WithEndpoint("http://jaeger:14268/api/traces"),
    ))
    
    tp := trace.NewTracerProvider(
        trace.WithBatcher(exporter),
        trace.WithResource(resource.NewWithAttributes(
            semconv.ServiceNameKey.String("user-service"),
        )),
    )
    
    otel.SetTracerProvider(tp)
    
    return func() { tp.Shutdown(context.Background()) }
}
```

### Создание spans

```go
func (s *UserService) GetUser(ctx context.Context, id string) (*User, error) {
    ctx, span := otel.Tracer("user-service").Start(ctx, "GetUser")
    defer span.End()
    
    span.SetAttributes(attribute.String("user_id", id))
    
    user, err := s.repo.FindByID(ctx, id)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
        return nil, err
    }
    
    return user, nil
}
```

### HTTP Middleware

```go
import "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

handler := otelhttp.NewHandler(router, "server")
```

### gRPC Interceptor

```go
import "go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"

server := grpc.NewServer(
    grpc.UnaryInterceptor(otelgrpc.UnaryServerInterceptor()),
    grpc.StreamInterceptor(otelgrpc.StreamServerInterceptor()),
)
```

## Correlation ID

```go
func CorrelationIDMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        correlationID := r.Header.Get("X-Correlation-ID")
        if correlationID == "" {
            correlationID = uuid.New().String()
        }
        
        ctx := context.WithValue(r.Context(), correlationIDKey, correlationID)
        w.Header().Set("X-Correlation-ID", correlationID)
        
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Передача в исходящие запросы
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
    if id := ctx.Value(correlationIDKey); id != nil {
        req.Header.Set("X-Correlation-ID", id.(string))
    }
    return c.httpClient.Do(req)
}
```

## Health & Readiness

```go
// /health — liveness (сервис жив?)
func HealthHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("ok"))
}

// /ready — readiness (готов принимать трафик?)
func ReadinessHandler(db *sql.DB, redis *redis.Client) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if err := db.Ping(); err != nil {
            http.Error(w, "db not ready", http.StatusServiceUnavailable)
            return
        }
        if err := redis.Ping(r.Context()).Err(); err != nil {
            http.Error(w, "redis not ready", http.StatusServiceUnavailable)
            return
        }
        w.WriteHeader(http.StatusOK)
    }
}
```

## Senior Tips

1. Structured logging с JSON
2. Correlation ID во всех логах и запросах
3. RED metrics: Rate, Errors, Duration
4. Trace ID в ответах для отладки
5. Dashboards в Grafana для каждого сервиса
6. Alerts на SLO нарушения
