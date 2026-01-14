# Distributed Tracing в Go

## Что такое Distributed Tracing?

Отслеживание запроса через все сервисы системы.

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Trace (trace_id: abc123)                     │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌──────────────────────────────────────────────────────────────┐   │
│  │ Span: API Gateway (span_id: 001)                              │   │
│  │ Duration: 250ms                                               │   │
│  └──────────────────────────────────────────────────────────────┘   │
│       │                                                              │
│       ├──────────────────────────────────────────────────┐          │
│       │ Span: User Service (span_id: 002, parent: 001)   │          │
│       │ Duration: 50ms                                    │          │
│       └──────────────────────────────────────────────────┘          │
│       │                                                              │
│       ├──────────────────────────────────────────────────────────┐  │
│       │ Span: Order Service (span_id: 003, parent: 001)          │  │
│       │ Duration: 180ms                                           │  │
│       │    │                                                      │  │
│       │    ├─────────────────────────────────────┐               │  │
│       │    │ Span: Database (span_id: 004)       │               │  │
│       │    │ Duration: 45ms                       │               │  │
│       │    └─────────────────────────────────────┘               │  │
│       │    │                                                      │  │
│       │    ├─────────────────────────────────────┐               │  │
│       │    │ Span: Cache (span_id: 005)          │               │  │
│       │    │ Duration: 5ms                        │               │  │
│       │    └─────────────────────────────────────┘               │  │
│       └──────────────────────────────────────────────────────────┘  │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Ключевые концепции

| Термин | Описание |
|--------|----------|
| Trace | Полный путь запроса через систему |
| Span | Единица работы (операция, вызов) |
| Trace ID | Уникальный идентификатор trace |
| Span ID | Уникальный идентификатор span |
| Parent Span ID | ID родительского span |
| Context Propagation | Передача trace context между сервисами |

---

## OpenTelemetry

Стандарт для observability. Объединяет traces, metrics, logs.

### Установка

```bash
go get go.opentelemetry.io/otel
go get go.opentelemetry.io/otel/sdk
go get go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc
go get go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp
```

### Инициализация

```go
package main

import (
    "context"
    "log"
    
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
    "go.opentelemetry.io/otel/propagation"
    "go.opentelemetry.io/otel/sdk/resource"
    sdktrace "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

func initTracer(ctx context.Context) (*sdktrace.TracerProvider, error) {
    // Exporter (отправка в Jaeger/Tempo/etc через OTLP)
    exporter, err := otlptracegrpc.New(ctx,
        otlptracegrpc.WithEndpoint("localhost:4317"),
        otlptracegrpc.WithInsecure(),
    )
    if err != nil {
        return nil, err
    }

    // Resource - информация о сервисе
    res, err := resource.Merge(
        resource.Default(),
        resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceName("my-service"),
            semconv.ServiceVersion("1.0.0"),
            semconv.DeploymentEnvironment("production"),
        ),
    )
    if err != nil {
        return nil, err
    }

    // TracerProvider
    tp := sdktrace.NewTracerProvider(
        sdktrace.WithBatcher(exporter),
        sdktrace.WithResource(res),
        sdktrace.WithSampler(sdktrace.AlwaysSample()), // Для production используйте sampling
    )

    // Устанавливаем глобально
    otel.SetTracerProvider(tp)
    otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
        propagation.TraceContext{},
        propagation.Baggage{},
    ))

    return tp, nil
}

func main() {
    ctx := context.Background()
    
    tp, err := initTracer(ctx)
    if err != nil {
        log.Fatal(err)
    }
    defer tp.Shutdown(ctx)

    // Ваше приложение
}
```

---

## Создание Spans

### Базовое использование

```go
import (
    "context"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/codes"
    "go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("my-service")

func processOrder(ctx context.Context, orderID string) error {
    // Создаём span
    ctx, span := tracer.Start(ctx, "processOrder")
    defer span.End()

    // Добавляем атрибуты
    span.SetAttributes(
        attribute.String("order.id", orderID),
        attribute.Int("order.items_count", 5),
    )

    // Вызываем другие функции (они создадут child spans)
    user, err := getUser(ctx, orderID)
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
        return err
    }

    span.SetAttributes(attribute.String("user.id", user.ID))

    if err := validateOrder(ctx, orderID); err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, "validation failed")
        return err
    }

    span.SetStatus(codes.Ok, "")
    return nil
}

func getUser(ctx context.Context, orderID string) (*User, error) {
    ctx, span := tracer.Start(ctx, "getUser")
    defer span.End()

    // Логика получения пользователя
    // ...

    return user, nil
}
```

### Span Events

```go
func processPayment(ctx context.Context, amount float64) error {
    ctx, span := tracer.Start(ctx, "processPayment")
    defer span.End()

    // Event - точка во времени внутри span
    span.AddEvent("payment_initiated", trace.WithAttributes(
        attribute.Float64("amount", amount),
    ))

    result, err := paymentGateway.Process(ctx, amount)
    if err != nil {
        span.AddEvent("payment_failed", trace.WithAttributes(
            attribute.String("error", err.Error()),
        ))
        return err
    }

    span.AddEvent("payment_completed", trace.WithAttributes(
        attribute.String("transaction_id", result.TransactionID),
    ))

    return nil
}
```

### Span Links

```go
// Связь между spans из разных traces
func processMessage(ctx context.Context, msg *Message) {
    // Извлекаем context из сообщения
    linkedCtx := otel.GetTextMapPropagator().Extract(ctx, msg.Headers)
    linkedSpanCtx := trace.SpanContextFromContext(linkedCtx)

    // Создаём span со ссылкой на оригинальный trace
    ctx, span := tracer.Start(ctx, "processMessage",
        trace.WithLinks(trace.Link{
            SpanContext: linkedSpanCtx,
            Attributes: []attribute.KeyValue{
                attribute.String("link.type", "follows_from"),
            },
        }),
    )
    defer span.End()

    // Обработка сообщения
}
```

---

## HTTP Instrumentation

### Автоматическая инструментация

```go
import "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

func main() {
    // Wrap handler
    handler := http.HandlerFunc(myHandler)
    wrappedHandler := otelhttp.NewHandler(handler, "my-server")

    http.Handle("/api/", wrappedHandler)
    http.ListenAndServe(":8080", nil)
}

// HTTP Client
func makeRequest(ctx context.Context) error {
    client := &http.Client{
        Transport: otelhttp.NewTransport(http.DefaultTransport),
    }

    req, _ := http.NewRequestWithContext(ctx, "GET", "http://other-service/api", nil)
    resp, err := client.Do(req)
    // ...
}
```

### Ручная инструментация

```go
func myHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    // Span уже создан otelhttp, получаем его
    span := trace.SpanFromContext(ctx)
    
    // Добавляем атрибуты
    span.SetAttributes(
        attribute.String("user.id", getUserID(r)),
        attribute.String("request.id", r.Header.Get("X-Request-ID")),
    )

    // Создаём child span для бизнес-логики
    ctx, childSpan := tracer.Start(ctx, "businessLogic")
    defer childSpan.End()

    result, err := processRequest(ctx, r)
    if err != nil {
        childSpan.RecordError(err)
        childSpan.SetStatus(codes.Error, err.Error())
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(result)
}
```

---

## gRPC Instrumentation

```go
import (
    "go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
    "google.golang.org/grpc"
)

// Server
func main() {
    server := grpc.NewServer(
        grpc.StatsHandler(otelgrpc.NewServerHandler()),
    )
    
    pb.RegisterMyServiceServer(server, &myServer{})
    // ...
}

// Client
func main() {
    conn, err := grpc.Dial(
        "localhost:50051",
        grpc.WithTransportCredentials(insecure.NewCredentials()),
        grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
    )
    // ...
}
```

---

## Database Instrumentation

### SQL

```go
import (
    "github.com/XSAM/otelsql"
    semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

func main() {
    // Wrap driver
    db, err := otelsql.Open("postgres", connStr,
        otelsql.WithAttributes(
            semconv.DBSystemPostgreSQL,
        ),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Все запросы будут трассироваться
    rows, err := db.QueryContext(ctx, "SELECT * FROM users WHERE id = $1", userID)
}
```

### Redis

```go
import "github.com/redis/go-redis/extra/redisotel/v9"

func main() {
    rdb := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })

    // Включаем tracing
    if err := redisotel.InstrumentTracing(rdb); err != nil {
        log.Fatal(err)
    }

    // Все операции будут трассироваться
    rdb.Get(ctx, "key")
}
```

---

## Context Propagation

### HTTP Headers

```go
// Отправка (автоматически с otelhttp)
// Заголовки: traceparent, tracestate

// Ручная инъекция
func injectContext(ctx context.Context, req *http.Request) {
    otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
}

// Ручное извлечение
func extractContext(ctx context.Context, req *http.Request) context.Context {
    return otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(req.Header))
}
```

### Message Queue (Kafka, RabbitMQ)

```go
// Producer - инъекция в headers сообщения
func sendMessage(ctx context.Context, msg *Message) {
    carrier := propagation.MapCarrier{}
    otel.GetTextMapPropagator().Inject(ctx, carrier)
    
    for k, v := range carrier {
        msg.Headers[k] = v
    }
    
    producer.Send(msg)
}

// Consumer - извлечение из headers
func handleMessage(msg *Message) {
    carrier := propagation.MapCarrier(msg.Headers)
    ctx := otel.GetTextMapPropagator().Extract(context.Background(), carrier)
    
    ctx, span := tracer.Start(ctx, "handleMessage")
    defer span.End()
    
    // Обработка
}
```

---

## Sampling

```go
// Always sample (для dev/staging)
sdktrace.WithSampler(sdktrace.AlwaysSample())

// Never sample
sdktrace.WithSampler(sdktrace.NeverSample())

// Probabilistic (10% запросов)
sdktrace.WithSampler(sdktrace.TraceIDRatioBased(0.1))

// Parent-based (наследует решение от parent span)
sdktrace.WithSampler(sdktrace.ParentBased(
    sdktrace.TraceIDRatioBased(0.1),
))

// Custom sampler
type customSampler struct{}

func (s customSampler) ShouldSample(p sdktrace.SamplingParameters) sdktrace.SamplingResult {
    // Всегда сэмплировать ошибки
    for _, attr := range p.Attributes {
        if attr.Key == "error" && attr.Value.AsBool() {
            return sdktrace.SamplingResult{Decision: sdktrace.RecordAndSample}
        }
    }
    
    // 10% остальных
    if rand.Float64() < 0.1 {
        return sdktrace.SamplingResult{Decision: sdktrace.RecordAndSample}
    }
    
    return sdktrace.SamplingResult{Decision: sdktrace.Drop}
}

func (s customSampler) Description() string {
    return "custom-sampler"
}
```

---

## Baggage

Передача данных через весь trace (не для sensitive данных!).

```go
import "go.opentelemetry.io/otel/baggage"

// Установка baggage
func setUserContext(ctx context.Context, userID string) context.Context {
    member, _ := baggage.NewMember("user.id", userID)
    bag, _ := baggage.New(member)
    return baggage.ContextWithBaggage(ctx, bag)
}

// Чтение baggage
func getUserFromBaggage(ctx context.Context) string {
    bag := baggage.FromContext(ctx)
    return bag.Member("user.id").Value()
}

// Baggage автоматически propagates через HTTP headers
```

---

## Интеграция с Logging

```go
import (
    "log/slog"
    "go.opentelemetry.io/otel/trace"
)

func logWithTrace(ctx context.Context, msg string, args ...any) {
    span := trace.SpanFromContext(ctx)
    spanCtx := span.SpanContext()
    
    logger := slog.Default().With(
        "trace_id", spanCtx.TraceID().String(),
        "span_id", spanCtx.SpanID().String(),
    )
    
    logger.Info(msg, args...)
}

// Middleware для автоматического добавления trace context в logger
func tracingLoggerMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ctx := r.Context()
        span := trace.SpanFromContext(ctx)
        spanCtx := span.SpanContext()
        
        logger := slog.Default().With(
            "trace_id", spanCtx.TraceID().String(),
            "span_id", spanCtx.SpanID().String(),
        )
        
        ctx = context.WithValue(ctx, "logger", logger)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

---

## Backends

### Jaeger

```go
import "go.opentelemetry.io/otel/exporters/jaeger"

exporter, err := jaeger.New(
    jaeger.WithCollectorEndpoint(
        jaeger.WithEndpoint("http://localhost:14268/api/traces"),
    ),
)
```

### OTLP (универсальный)

```go
// gRPC
exporter, err := otlptracegrpc.New(ctx,
    otlptracegrpc.WithEndpoint("localhost:4317"),
    otlptracegrpc.WithInsecure(),
)

// HTTP
exporter, err := otlptracehttp.New(ctx,
    otlptracehttp.WithEndpoint("localhost:4318"),
    otlptracehttp.WithInsecure(),
)
```

### Stdout (для отладки)

```go
import "go.opentelemetry.io/otel/exporters/stdout/stdouttrace"

exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
```

---

## Best Practices

### 1. Именование spans

```go
// ХОРОШО - описывает операцию
tracer.Start(ctx, "HTTP GET /api/users")
tracer.Start(ctx, "DB SELECT users")
tracer.Start(ctx, "Redis GET user:123")
tracer.Start(ctx, "Kafka SEND orders")

// ПЛОХО - слишком общее
tracer.Start(ctx, "process")
tracer.Start(ctx, "handle")
```

### 2. Атрибуты

```go
// Используйте semantic conventions
import semconv "go.opentelemetry.io/otel/semconv/v1.24.0"

span.SetAttributes(
    semconv.HTTPMethod("GET"),
    semconv.HTTPRoute("/api/users/:id"),
    semconv.HTTPStatusCode(200),
    semconv.DBSystem("postgresql"),
    semconv.DBStatement("SELECT * FROM users WHERE id = $1"),
)
```

### 3. Обработка ошибок

```go
if err != nil {
    span.RecordError(err)
    span.SetStatus(codes.Error, err.Error())
    return err
}

span.SetStatus(codes.Ok, "")
```

### 4. Не создавайте слишком много spans

```go
// ПЛОХО - span на каждую итерацию
for _, item := range items {
    ctx, span := tracer.Start(ctx, "processItem")
    process(item)
    span.End()
}

// ХОРОШО - один span с атрибутами
ctx, span := tracer.Start(ctx, "processItems")
span.SetAttributes(attribute.Int("items.count", len(items)))
for _, item := range items {
    process(item)
}
span.End()
```

---

## Вопросы на собеседовании

1. **Что такое distributed tracing и зачем он нужен?**
   - Отслеживание запроса через все сервисы
   - Понимание latency и bottlenecks
   - Debugging в микросервисной архитектуре

2. **Разница между trace, span и event?**
   - Trace: полный путь запроса (дерево spans)
   - Span: единица работы с началом и концом
   - Event: точка во времени внутри span

3. **Как работает context propagation?**
   - Trace context передаётся в HTTP headers (traceparent)
   - Или в message headers для async communication
   - Каждый сервис извлекает context и создаёт child spans

4. **Когда использовать sampling?**
   - Production с высоким трафиком
   - Для снижения нагрузки на tracing backend
   - Важно: всегда сэмплировать ошибки

5. **Как коррелировать logs и traces?**
   - Добавлять trace_id и span_id в каждый лог
   - Использовать structured logging
   - В Grafana/Loki можно переходить от лога к trace
