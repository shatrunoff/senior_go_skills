# Logging в Go

## Эволюция логирования в Go

```
log (stdlib)  →  logrus/zap/zerolog  →  slog (Go 1.21+)
   простой         structured            stdlib structured
```

---

## log (стандартная библиотека)

Простой, но ограниченный.

```go
import "log"

func main() {
    log.Println("Server starting...")
    log.Printf("Listening on port %d", 8080)
    
    // С префиксом
    log.SetPrefix("[APP] ")
    log.Println("Ready")  // [APP] 2024/01/15 10:30:00 Ready
    
    // Флаги форматирования
    log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
    log.Println("With file info")  // 2024/01/15 10:30:00 main.go:15: With file info
    
    // Fatal - логирует и вызывает os.Exit(1)
    if err != nil {
        log.Fatal(err)
    }
    
    // Panic - логирует и вызывает panic
    log.Panic("critical error")
}
```

### Кастомный logger

```go
var (
    infoLog  = log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)
    errorLog = log.New(os.Stderr, "ERROR: ", log.Ldate|log.Ltime|log.Lshortfile)
)

func main() {
    infoLog.Println("Application started")
    errorLog.Println("Something went wrong")
}
```

---

## slog (Go 1.21+) - РЕКОМЕНДУЕТСЯ

Structured logging в стандартной библиотеке.

### Базовое использование

```go
import "log/slog"

func main() {
    // Default text handler
    slog.Info("Server starting", "port", 8080)
    // 2024/01/15 10:30:00 INFO Server starting port=8080
    
    slog.Warn("High memory usage", "used_mb", 1500, "threshold_mb", 1024)
    
    slog.Error("Failed to connect", "error", err, "host", "db.example.com")
}
```

### JSON Handler (для production)

```go
func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)
    
    slog.Info("Request processed", 
        "method", "GET",
        "path", "/api/users",
        "duration_ms", 45,
    )
    // {"time":"2024-01-15T10:30:00Z","level":"INFO","msg":"Request processed","method":"GET","path":"/api/users","duration_ms":45}
}
```

### Уровни логирования

```go
opts := &slog.HandlerOptions{
    Level: slog.LevelDebug, // Debug, Info, Warn, Error
}
logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))

// Динамическое изменение уровня
var levelVar slog.LevelVar
levelVar.Set(slog.LevelInfo)

opts := &slog.HandlerOptions{
    Level: &levelVar,
}
logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))

// Позже можно изменить
levelVar.Set(slog.LevelDebug)
```

### Группировка атрибутов

```go
slog.Info("User action",
    slog.Group("user",
        slog.String("id", "123"),
        slog.String("name", "John"),
    ),
    slog.Group("request",
        slog.String("method", "POST"),
        slog.String("path", "/api/orders"),
    ),
)
// {"time":"...","level":"INFO","msg":"User action","user":{"id":"123","name":"John"},"request":{"method":"POST","path":"/api/orders"}}
```

### Logger с контекстом

```go
// Создаём logger с постоянными атрибутами
logger := slog.Default().With(
    "service", "user-api",
    "version", "1.2.3",
)

// Все логи будут содержать service и version
logger.Info("Request received")
logger.Error("Database error", "error", err)
```

### Context-aware logging

```go
func handleRequest(ctx context.Context, w http.ResponseWriter, r *http.Request) {
    // Получаем request ID из context
    requestID := ctx.Value("request_id").(string)
    
    logger := slog.Default().With("request_id", requestID)
    
    logger.Info("Processing request", "path", r.URL.Path)
    
    // Передаём logger дальше
    result, err := processWithLogger(ctx, logger)
    if err != nil {
        logger.Error("Processing failed", "error", err)
    }
}
```

### Кастомный Handler

```go
type SensitiveDataHandler struct {
    slog.Handler
    sensitiveKeys map[string]bool
}

func (h *SensitiveDataHandler) Handle(ctx context.Context, r slog.Record) error {
    // Маскируем sensitive данные
    r.Attrs(func(a slog.Attr) bool {
        if h.sensitiveKeys[a.Key] {
            a.Value = slog.StringValue("***REDACTED***")
        }
        return true
    })
    return h.Handler.Handle(ctx, r)
}

func NewSensitiveDataHandler(h slog.Handler, keys []string) *SensitiveDataHandler {
    m := make(map[string]bool)
    for _, k := range keys {
        m[k] = true
    }
    return &SensitiveDataHandler{Handler: h, sensitiveKeys: m}
}
```

---

## zap (Uber) - High Performance

Самый быстрый structured logger.

```go
import "go.uber.org/zap"

func main() {
    // Production logger (JSON)
    logger, _ := zap.NewProduction()
    defer logger.Sync()
    
    logger.Info("Server starting",
        zap.String("host", "localhost"),
        zap.Int("port", 8080),
    )
    
    // Development logger (human-readable)
    logger, _ = zap.NewDevelopment()
    logger.Debug("Debug message")
}
```

### Sugar logger (удобнее, но медленнее)

```go
sugar := logger.Sugar()

sugar.Infow("Request processed",
    "method", "GET",
    "path", "/api/users",
    "duration", 45*time.Millisecond,
)

// Printf-style
sugar.Infof("User %s logged in", username)
```

### Конфигурация

```go
cfg := zap.Config{
    Level:       zap.NewAtomicLevelAt(zap.InfoLevel),
    Development: false,
    Encoding:    "json",
    EncoderConfig: zapcore.EncoderConfig{
        TimeKey:        "timestamp",
        LevelKey:       "level",
        NameKey:        "logger",
        CallerKey:      "caller",
        MessageKey:     "message",
        StacktraceKey:  "stacktrace",
        LineEnding:     zapcore.DefaultLineEnding,
        EncodeLevel:    zapcore.LowercaseLevelEncoder,
        EncodeTime:     zapcore.ISO8601TimeEncoder,
        EncodeDuration: zapcore.MillisDurationEncoder,
        EncodeCaller:   zapcore.ShortCallerEncoder,
    },
    OutputPaths:      []string{"stdout"},
    ErrorOutputPaths: []string{"stderr"},
}

logger, _ := cfg.Build()
```

### Добавление полей

```go
// Logger с постоянными полями
logger = logger.With(
    zap.String("service", "user-api"),
    zap.String("environment", "production"),
)

// Все последующие логи будут содержать эти поля
logger.Info("Request received")
```

---

## zerolog - Zero Allocation

Минимальные аллокации, очень быстрый.

```go
import "github.com/rs/zerolog"
import "github.com/rs/zerolog/log"

func main() {
    // Глобальный logger
    log.Info().
        Str("service", "api").
        Int("port", 8080).
        Msg("Server starting")
    
    // Pretty output для разработки
    log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
    
    // С timestamp
    zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
}
```

### Контекстный logger

```go
logger := zerolog.New(os.Stdout).With().
    Timestamp().
    Str("service", "user-api").
    Logger()

logger.Info().
    Str("user_id", "123").
    Msg("User logged in")
```

### Уровни и sampling

```go
// Установка уровня
zerolog.SetGlobalLevel(zerolog.InfoLevel)

// Sampling - логировать только каждое N-ое сообщение
sampled := log.Sample(&zerolog.BasicSampler{N: 10})
sampled.Info().Msg("This will be logged every 10th time")
```

---

## Best Practices

### 1. Structured logging

```go
// ПЛОХО
log.Printf("User %s failed to login: %v", userID, err)

// ХОРОШО
slog.Error("Login failed",
    "user_id", userID,
    "error", err,
    "ip", clientIP,
)
```

### 2. Уровни логирования

```go
// DEBUG - детальная информация для отладки
slog.Debug("Cache lookup", "key", key, "hit", hit)

// INFO - нормальные события
slog.Info("Request processed", "method", method, "path", path, "duration_ms", dur)

// WARN - потенциальные проблемы
slog.Warn("High latency detected", "latency_ms", latency, "threshold_ms", threshold)

// ERROR - ошибки, требующие внимания
slog.Error("Database connection failed", "error", err, "host", host)
```

### 3. Не логировать sensitive данные

```go
// ПЛОХО
slog.Info("User authenticated", "password", password)

// ХОРОШО
slog.Info("User authenticated", "user_id", userID)

// Маскирование
func maskEmail(email string) string {
    parts := strings.Split(email, "@")
    if len(parts) != 2 {
        return "***"
    }
    return parts[0][:2] + "***@" + parts[1]
}
```

### 4. Request ID для трассировки

```go
func requestIDMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        requestID := r.Header.Get("X-Request-ID")
        if requestID == "" {
            requestID = uuid.New().String()
        }
        
        ctx := context.WithValue(r.Context(), "request_id", requestID)
        
        // Logger с request_id
        logger := slog.Default().With("request_id", requestID)
        ctx = context.WithValue(ctx, "logger", logger)
        
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func handler(w http.ResponseWriter, r *http.Request) {
    logger := r.Context().Value("logger").(*slog.Logger)
    logger.Info("Processing request")
}
```

### 5. Логирование ошибок с контекстом

```go
func processOrder(ctx context.Context, orderID string) error {
    logger := getLogger(ctx).With("order_id", orderID)
    
    user, err := getUser(ctx, orderID)
    if err != nil {
        logger.Error("Failed to get user", "error", err)
        return fmt.Errorf("get user: %w", err)
    }
    
    logger = logger.With("user_id", user.ID)
    
    if err := validateOrder(ctx, orderID); err != nil {
        logger.Error("Order validation failed", "error", err)
        return fmt.Errorf("validate order: %w", err)
    }
    
    logger.Info("Order processed successfully")
    return nil
}
```

### 6. Sampling для high-volume логов

```go
// Логировать только 1% debug сообщений
var debugSampler = &slog.HandlerOptions{
    Level: slog.LevelDebug,
}

// Или с zap
logger := zap.New(
    zapcore.NewSamplerWithOptions(
        core,
        time.Second,  // интервал
        100,          // первые N сообщений
        10,           // потом каждое M-ое
    ),
)
```

---

## Интеграция с observability

### Correlation с traces

```go
import "go.opentelemetry.io/otel/trace"

func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    span := trace.SpanFromContext(ctx)
    
    logger := slog.Default().With(
        "trace_id", span.SpanContext().TraceID().String(),
        "span_id", span.SpanContext().SpanID().String(),
    )
    
    logger.Info("Processing request")
}
```

### Отправка в Loki/ELK

```go
// Loki через Promtail - просто пишем JSON в stdout
// Promtail собирает и отправляет в Loki

// Для ELK - аналогично, Filebeat собирает логи

// Или напрямую через HTTP
type LokiHandler struct {
    client *http.Client
    url    string
}

func (h *LokiHandler) Handle(ctx context.Context, r slog.Record) error {
    // Форматируем и отправляем в Loki
    // ...
}
```

---

## Тестирование логов

```go
func TestLogging(t *testing.T) {
    var buf bytes.Buffer
    logger := slog.New(slog.NewJSONHandler(&buf, nil))
    
    // Используем logger в тестируемом коде
    processWithLogger(logger, input)
    
    // Проверяем логи
    var logEntry map[string]any
    json.Unmarshal(buf.Bytes(), &logEntry)
    
    assert.Equal(t, "INFO", logEntry["level"])
    assert.Contains(t, logEntry["msg"], "processed")
}
```

---

## Сравнение библиотек

| Библиотека | Скорость | Аллокации | Structured | Stdlib |
|------------|----------|-----------|------------|--------|
| log | Средняя | Средние | Нет | Да |
| slog | Быстрая | Низкие | Да | Да (1.21+) |
| zap | Очень быстрая | Минимальные | Да | Нет |
| zerolog | Очень быстрая | Zero | Да | Нет |
| logrus | Медленная | Высокие | Да | Нет |

### Рекомендации

- **Новые проекты Go 1.21+**: slog
- **High-performance**: zap или zerolog
- **Legacy проекты**: постепенная миграция на slog

---

## Вопросы на собеседовании

1. **Почему structured logging лучше printf-style?**
   - Машиночитаемый формат (JSON)
   - Легко парсить и искать
   - Типизированные поля
   - Интеграция с log aggregation системами

2. **Как выбрать уровень логирования?**
   - DEBUG: детали для отладки, не в production
   - INFO: нормальные события, бизнес-метрики
   - WARN: потенциальные проблемы, degradation
   - ERROR: ошибки, требующие внимания

3. **Как избежать логирования sensitive данных?**
   - Whitelist подход - логировать только разрешённые поля
   - Маскирование (email, телефон)
   - Кастомные handlers для фильтрации
   - Code review

4. **Как коррелировать логи с traces?**
   - Добавлять trace_id и span_id в каждый лог
   - Использовать context для передачи
   - Интеграция slog/zap с OpenTelemetry

5. **Когда использовать sampling?**
   - High-volume debug логи
   - Повторяющиеся события
   - Когда полный лог слишком дорогой
