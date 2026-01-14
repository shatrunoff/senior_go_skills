# Metrics в Go

## Типы метрик

```
┌─────────────────────────────────────────────────────────────┐
│                      METRIC TYPES                            │
├─────────────────┬─────────────────┬─────────────────────────┤
│    COUNTER      │     GAUGE       │      HISTOGRAM          │
├─────────────────┼─────────────────┼─────────────────────────┤
│ Только растёт   │ Может расти и   │ Распределение значений  │
│                 │ уменьшаться     │                         │
├─────────────────┼─────────────────┼─────────────────────────┤
│ • Requests      │ • Temperature   │ • Request duration      │
│ • Errors        │ • Memory usage  │ • Response size         │
│ • Bytes sent    │ • Active conns  │ • Queue wait time       │
└─────────────────┴─────────────────┴─────────────────────────┘
```

### Counter
- Монотонно возрастающее значение
- Сбрасывается только при рестарте
- Примеры: количество запросов, ошибок, обработанных сообщений

### Gauge
- Текущее значение, может увеличиваться и уменьшаться
- Примеры: температура, использование памяти, количество активных соединений

### Histogram
- Распределение значений по бакетам
- Автоматически считает count и sum
- Примеры: время ответа, размер запроса

### Summary
- Похож на histogram, но считает квантили на клиенте
- Менее предпочтителен (нельзя агрегировать между инстансами)

---

## Prometheus Client

### Установка

```bash
go get github.com/prometheus/client_golang/prometheus
go get github.com/prometheus/client_golang/prometheus/promhttp
```

### Базовый пример

```go
package main

import (
    "net/http"
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    requestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "path", "status"},
    )
    
    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration in seconds",
            Buckets: prometheus.DefBuckets, // .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
        },
        []string{"method", "path"},
    )
    
    activeConnections = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "active_connections",
            Help: "Number of active connections",
        },
    )
)

func init() {
    prometheus.MustRegister(requestsTotal)
    prometheus.MustRegister(requestDuration)
    prometheus.MustRegister(activeConnections)
}

func main() {
    // Metrics endpoint
    http.Handle("/metrics", promhttp.Handler())
    
    // Application endpoints
    http.HandleFunc("/api/users", metricsMiddleware(usersHandler))
    
    http.ListenAndServe(":8080", nil)
}

func metricsMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        
        // Wrap ResponseWriter to capture status code
        wrapped := &responseWriter{ResponseWriter: w, statusCode: 200}
        
        next(wrapped, r)
        
        duration := time.Since(start).Seconds()
        
        requestsTotal.WithLabelValues(r.Method, r.URL.Path, fmt.Sprintf("%d", wrapped.statusCode)).Inc()
        requestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
    }
}

type responseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.statusCode = code
    rw.ResponseWriter.WriteHeader(code)
}
```

---

## Naming Conventions

```go
// Формат: <namespace>_<subsystem>_<name>_<unit>

// ХОРОШО
"myapp_http_requests_total"
"myapp_http_request_duration_seconds"
"myapp_db_connections_active"
"myapp_cache_hits_total"
"myapp_queue_size_messages"

// ПЛОХО
"requests"           // Нет namespace
"http_request_time"  // Нет unit
"HTTPRequests"       // CamelCase
```

### Правила именования

1. Используйте snake_case
2. Добавляйте namespace (имя приложения)
3. Указывайте единицы измерения в суффиксе (_seconds, _bytes, _total)
4. Counter должен заканчиваться на _total
5. Используйте базовые единицы (seconds, bytes, не milliseconds, kilobytes)

---

## Labels (метки)

```go
// Labels добавляют измерения к метрике
requestsTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{
        Name: "http_requests_total",
        Help: "Total HTTP requests",
    },
    []string{"method", "path", "status"}, // Label names
)

// Использование
requestsTotal.WithLabelValues("GET", "/api/users", "200").Inc()
requestsTotal.WithLabelValues("POST", "/api/users", "201").Inc()
requestsTotal.WithLabelValues("GET", "/api/users", "500").Inc()

// Или с именованными labels
requestsTotal.With(prometheus.Labels{
    "method": "GET",
    "path":   "/api/users",
    "status": "200",
}).Inc()
```

### Cardinality (ВАЖНО!)

```go
// ПЛОХО - высокая cardinality
requestsTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{Name: "requests_total"},
    []string{"user_id"},  // Миллионы уникальных значений!
)

// ПЛОХО - unbounded labels
requestsTotal.WithLabelValues(r.URL.Path) // /users/123, /users/456, ...

// ХОРОШО - ограниченное количество значений
requestsTotal = prometheus.NewCounterVec(
    prometheus.CounterOpts{Name: "requests_total"},
    []string{"method", "endpoint", "status"}, // GET, POST, ... | /users, /orders, ... | 2xx, 4xx, 5xx
)

// Нормализация path
func normalizePath(path string) string {
    // /users/123 -> /users/:id
    // /orders/456/items/789 -> /orders/:id/items/:id
    re := regexp.MustCompile(`/\d+`)
    return re.ReplaceAllString(path, "/:id")
}
```

---

## Custom Collectors

```go
type DatabaseCollector struct {
    db *sql.DB
    
    connectionsActive *prometheus.Desc
    connectionsIdle   *prometheus.Desc
    queryDuration     *prometheus.Desc
}

func NewDatabaseCollector(db *sql.DB) *DatabaseCollector {
    return &DatabaseCollector{
        db: db,
        connectionsActive: prometheus.NewDesc(
            "db_connections_active",
            "Number of active database connections",
            nil, nil,
        ),
        connectionsIdle: prometheus.NewDesc(
            "db_connections_idle",
            "Number of idle database connections",
            nil, nil,
        ),
    }
}

func (c *DatabaseCollector) Describe(ch chan<- *prometheus.Desc) {
    ch <- c.connectionsActive
    ch <- c.connectionsIdle
}

func (c *DatabaseCollector) Collect(ch chan<- prometheus.Metric) {
    stats := c.db.Stats()
    
    ch <- prometheus.MustNewConstMetric(
        c.connectionsActive,
        prometheus.GaugeValue,
        float64(stats.InUse),
    )
    ch <- prometheus.MustNewConstMetric(
        c.connectionsIdle,
        prometheus.GaugeValue,
        float64(stats.Idle),
    )
}

// Регистрация
func main() {
    db, _ := sql.Open("postgres", connStr)
    prometheus.MustRegister(NewDatabaseCollector(db))
}
```

---

## Histogram Buckets

```go
// Default buckets (для HTTP latency)
prometheus.DefBuckets // .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10

// Custom buckets для быстрых операций
prometheus.HistogramOpts{
    Name:    "cache_operation_duration_seconds",
    Buckets: []float64{.0001, .0005, .001, .005, .01, .05, .1},
}

// Linear buckets
prometheus.LinearBuckets(start, width, count)
prometheus.LinearBuckets(0, 0.1, 10) // 0, 0.1, 0.2, ..., 0.9

// Exponential buckets
prometheus.ExponentialBuckets(start, factor, count)
prometheus.ExponentialBuckets(0.001, 2, 10) // 0.001, 0.002, 0.004, ..., 0.512
```

### Выбор buckets

```go
// Для HTTP latency (типичный веб-сервис)
Buckets: []float64{.01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}

// Для быстрых операций (cache, memory)
Buckets: []float64{.0001, .0005, .001, .005, .01, .05}

// Для долгих операций (batch jobs)
Buckets: []float64{1, 5, 10, 30, 60, 120, 300, 600}
```

---

## RED Method

Стандартный набор метрик для сервисов:

```go
var (
    // Rate - количество запросов в секунду
    requestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total HTTP requests",
        },
        []string{"method", "path", "status"},
    )
    
    // Errors - количество ошибок
    errorsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_errors_total",
            Help: "Total HTTP errors",
        },
        []string{"method", "path", "error_type"},
    )
    
    // Duration - время обработки
    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "path"},
    )
)
```

---

## USE Method

Для ресурсов (CPU, memory, connections):

```go
var (
    // Utilization - насколько занят ресурс
    cpuUtilization = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "cpu_utilization_ratio",
            Help: "CPU utilization (0-1)",
        },
    )
    
    // Saturation - очередь/backlog
    connectionQueueSize = prometheus.NewGauge(
        prometheus.GaugeOpts{
            Name: "connection_queue_size",
            Help: "Number of connections waiting",
        },
    )
    
    // Errors - ошибки ресурса
    connectionErrors = prometheus.NewCounter(
        prometheus.CounterOpts{
            Name: "connection_errors_total",
            Help: "Total connection errors",
        },
    )
)
```

---

## Runtime Metrics

```go
import "github.com/prometheus/client_golang/prometheus/collectors"

func init() {
    // Go runtime metrics (goroutines, GC, memory)
    prometheus.MustRegister(collectors.NewGoCollector())
    
    // Process metrics (CPU, memory, file descriptors)
    prometheus.MustRegister(collectors.NewProcessCollector(
        collectors.ProcessCollectorOpts{},
    ))
}
```

Доступные метрики:
- `go_goroutines` - количество горутин
- `go_gc_duration_seconds` - время GC
- `go_memstats_alloc_bytes` - выделенная память
- `process_cpu_seconds_total` - CPU time
- `process_resident_memory_bytes` - RSS

---

## Middleware для HTTP

```go
func PrometheusMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        path := normalizePath(r.URL.Path)
        
        // Wrap response writer
        wrapped := &statusRecorder{ResponseWriter: w, statusCode: 200}
        
        // Track in-flight requests
        inFlightRequests.WithLabelValues(path).Inc()
        defer inFlightRequests.WithLabelValues(path).Dec()
        
        // Call handler
        next.ServeHTTP(wrapped, r)
        
        // Record metrics
        duration := time.Since(start).Seconds()
        status := strconv.Itoa(wrapped.statusCode)
        
        requestsTotal.WithLabelValues(r.Method, path, status).Inc()
        requestDuration.WithLabelValues(r.Method, path).Observe(duration)
        responseSize.WithLabelValues(r.Method, path).Observe(float64(wrapped.size))
    })
}

type statusRecorder struct {
    http.ResponseWriter
    statusCode int
    size       int
}

func (r *statusRecorder) WriteHeader(code int) {
    r.statusCode = code
    r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
    size, err := r.ResponseWriter.Write(b)
    r.size += size
    return size, err
}
```

---

## gRPC Metrics

```go
import (
    "github.com/grpc-ecosystem/go-grpc-prometheus"
    "google.golang.org/grpc"
)

func main() {
    // Регистрируем метрики
    grpcMetrics := grpc_prometheus.NewServerMetrics()
    prometheus.MustRegister(grpcMetrics)
    
    // Создаём сервер с interceptors
    server := grpc.NewServer(
        grpc.StreamInterceptor(grpcMetrics.StreamServerInterceptor()),
        grpc.UnaryInterceptor(grpcMetrics.UnaryServerInterceptor()),
    )
    
    // Инициализируем метрики для всех методов
    grpcMetrics.InitializeMetrics(server)
    
    // Metrics endpoint
    http.Handle("/metrics", promhttp.Handler())
    go http.ListenAndServe(":9090", nil)
    
    // gRPC server
    lis, _ := net.Listen("tcp", ":50051")
    server.Serve(lis)
}
```

---

## Push Gateway (для batch jobs)

```go
import "github.com/prometheus/client_golang/prometheus/push"

func main() {
    // Метрики для batch job
    jobDuration := prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "batch_job_duration_seconds",
        Help: "Duration of batch job",
    })
    
    processedItems := prometheus.NewCounter(prometheus.CounterOpts{
        Name: "batch_job_processed_items_total",
        Help: "Total processed items",
    })
    
    registry := prometheus.NewRegistry()
    registry.MustRegister(jobDuration, processedItems)
    
    // Выполняем job
    start := time.Now()
    count := runBatchJob()
    
    // Записываем метрики
    jobDuration.Set(time.Since(start).Seconds())
    processedItems.Add(float64(count))
    
    // Push в Pushgateway
    err := push.New("http://pushgateway:9091", "batch_job").
        Grouping("instance", hostname).
        Gatherer(registry).
        Push()
    
    if err != nil {
        log.Printf("Failed to push metrics: %v", err)
    }
}
```

---

## Alerting Rules (Prometheus)

```yaml
# alerts.yml
groups:
  - name: application
    rules:
      - alert: HighErrorRate
        expr: |
          sum(rate(http_requests_total{status=~"5.."}[5m])) 
          / sum(rate(http_requests_total[5m])) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "High error rate detected"
          description: "Error rate is {{ $value | humanizePercentage }}"
      
      - alert: HighLatency
        expr: |
          histogram_quantile(0.95, 
            sum(rate(http_request_duration_seconds_bucket[5m])) by (le)
          ) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High latency detected"
          description: "P95 latency is {{ $value }}s"
      
      - alert: TooManyGoroutines
        expr: go_goroutines > 10000
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Too many goroutines"
```

---

## Grafana Dashboards

### Полезные PromQL запросы

```promql
# Request rate
sum(rate(http_requests_total[5m])) by (path)

# Error rate
sum(rate(http_requests_total{status=~"5.."}[5m])) 
/ sum(rate(http_requests_total[5m]))

# P50, P95, P99 latency
histogram_quantile(0.50, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))
histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))
histogram_quantile(0.99, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))

# Average latency
sum(rate(http_request_duration_seconds_sum[5m])) 
/ sum(rate(http_request_duration_seconds_count[5m]))

# Goroutines
go_goroutines

# Memory usage
go_memstats_alloc_bytes / 1024 / 1024  # MB

# GC pause time
rate(go_gc_duration_seconds_sum[5m])
```

---

## Тестирование метрик

```go
func TestMetrics(t *testing.T) {
    // Создаём registry для теста
    reg := prometheus.NewRegistry()
    
    counter := prometheus.NewCounter(prometheus.CounterOpts{
        Name: "test_counter",
    })
    reg.MustRegister(counter)
    
    // Выполняем действие
    counter.Inc()
    counter.Inc()
    
    // Проверяем метрику
    metrics, err := reg.Gather()
    require.NoError(t, err)
    
    var found bool
    for _, m := range metrics {
        if m.GetName() == "test_counter" {
            found = true
            require.Equal(t, float64(2), m.GetMetric()[0].GetCounter().GetValue())
        }
    }
    require.True(t, found)
}
```

---

## Вопросы на собеседовании

1. **Разница между Counter, Gauge и Histogram?**
   - Counter: только растёт (requests, errors)
   - Gauge: текущее значение (memory, connections)
   - Histogram: распределение (latency, size)

2. **Что такое cardinality и почему это важно?**
   - Количество уникальных комбинаций labels
   - Высокая cardinality = много памяти в Prometheus
   - Избегать unbounded labels (user_id, request_id)

3. **Как выбрать buckets для histogram?**
   - Основываясь на ожидаемом распределении
   - Больше buckets вокруг типичных значений
   - Учитывать SLO (если P99 < 1s, нужны buckets до 1s)

4. **RED vs USE методы?**
   - RED для сервисов: Rate, Errors, Duration
   - USE для ресурсов: Utilization, Saturation, Errors

5. **Когда использовать Push Gateway?**
   - Batch jobs (короткоживущие процессы)
   - Serverless functions
   - Когда Prometheus не может scrape напрямую
