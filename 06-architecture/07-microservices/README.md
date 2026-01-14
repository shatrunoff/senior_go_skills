# Microservices

## Характеристики

- Независимое развёртывание
- Своя база данных (Database per Service)
- Общение через API (HTTP, gRPC, Events)
- Организация вокруг бизнес-возможностей
- Децентрализованное управление данными

## Паттерны коммуникации

### Synchronous (HTTP/gRPC)

```go
// gRPC клиент
type OrderService struct {
    userClient pb.UserServiceClient
}

func (s *OrderService) CreateOrder(ctx context.Context, userID string) (*Order, error) {
    // Синхронный вызов другого сервиса
    user, err := s.userClient.GetUser(ctx, &pb.GetUserRequest{Id: userID})
    if err != nil {
        return nil, fmt.Errorf("get user: %w", err)
    }
    
    order := &Order{
        UserID:   userID,
        UserName: user.Name,
    }
    // ...
    return order, nil
}
```

### Asynchronous (Events/Messages)

```go
// Publisher
type OrderService struct {
    publisher EventPublisher
}

func (s *OrderService) ConfirmOrder(ctx context.Context, orderID string) error {
    // ... confirm order
    
    event := OrderConfirmedEvent{
        OrderID:   orderID,
        Timestamp: time.Now(),
    }
    
    return s.publisher.Publish(ctx, "orders.confirmed", event)
}

// Subscriber (другой сервис)
type ShippingService struct{}

func (s *ShippingService) HandleOrderConfirmed(ctx context.Context, event OrderConfirmedEvent) error {
    // Создать shipment
    return s.createShipment(ctx, event.OrderID)
}
```

## Service Discovery

```go
// С Consul
type ServiceDiscovery struct {
    consul *consul.Client
}

func (d *ServiceDiscovery) GetServiceURL(name string) (string, error) {
    services, _, err := d.consul.Health().Service(name, "", true, nil)
    if err != nil {
        return "", err
    }
    if len(services) == 0 {
        return "", ErrServiceNotFound
    }
    
    // Round-robin или random
    svc := services[rand.Intn(len(services))]
    return fmt.Sprintf("http://%s:%d", svc.Service.Address, svc.Service.Port), nil
}
```

## Circuit Breaker

```go
type CircuitBreaker struct {
    failures    int
    threshold   int
    state       State  // Closed, Open, HalfOpen
    lastFailure time.Time
    timeout     time.Duration
    mu          sync.Mutex
}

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

## Saga Pattern

Распределённые транзакции через компенсации.

```go
type CreateOrderSaga struct {
    orderService   OrderService
    paymentService PaymentService
    inventoryService InventoryService
}

func (s *CreateOrderSaga) Execute(ctx context.Context, cmd CreateOrderCommand) error {
    // Step 1: Create Order
    order, err := s.orderService.Create(ctx, cmd)
    if err != nil {
        return err
    }
    
    // Step 2: Reserve Inventory
    err = s.inventoryService.Reserve(ctx, order.Items)
    if err != nil {
        // Compensate: Cancel Order
        s.orderService.Cancel(ctx, order.ID)
        return err
    }
    
    // Step 3: Process Payment
    err = s.paymentService.Charge(ctx, order.Total)
    if err != nil {
        // Compensate: Release Inventory, Cancel Order
        s.inventoryService.Release(ctx, order.Items)
        s.orderService.Cancel(ctx, order.ID)
        return err
    }
    
    // Step 4: Confirm Order
    return s.orderService.Confirm(ctx, order.ID)
}
```

## API Gateway

```go
type Gateway struct {
    routes map[string]string  // path -> service
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    // Routing
    service := g.findService(r.URL.Path)
    
    // Auth
    if err := g.authenticate(r); err != nil {
        http.Error(w, "unauthorized", http.StatusUnauthorized)
        return
    }
    
    // Rate limiting
    if !g.rateLimiter.Allow(r) {
        http.Error(w, "too many requests", http.StatusTooManyRequests)
        return
    }
    
    // Proxy
    g.proxy(w, r, service)
}
```

## Health Checks

```go
type HealthChecker struct {
    checks map[string]func() error
}

func (h *HealthChecker) Check() HealthStatus {
    status := HealthStatus{
        Status: "healthy",
        Checks: make(map[string]string),
    }
    
    for name, check := range h.checks {
        if err := check(); err != nil {
            status.Status = "unhealthy"
            status.Checks[name] = err.Error()
        } else {
            status.Checks[name] = "ok"
        }
    }
    
    return status
}

// Регистрация проверок
checker.Register("database", func() error {
    return db.Ping()
})
checker.Register("redis", func() error {
    return redis.Ping().Err()
})
```

## Distributed Tracing

```go
import "go.opentelemetry.io/otel"

func (s *OrderService) CreateOrder(ctx context.Context, req CreateOrderRequest) (*Order, error) {
    ctx, span := otel.Tracer("order-service").Start(ctx, "CreateOrder")
    defer span.End()
    
    span.SetAttributes(
        attribute.String("customer_id", req.CustomerID),
    )
    
    // Вызов другого сервиса — trace propagation
    user, err := s.userClient.GetUser(ctx, req.CustomerID)
    if err != nil {
        span.RecordError(err)
        return nil, err
    }
    
    // ...
}
```

## Структура сервиса

```
order-service/
├── cmd/
│   └── server/main.go
├── internal/
│   ├── domain/
│   ├── application/
│   ├── infrastructure/
│   └── interfaces/
│       ├── http/
│       └── grpc/
├── api/
│   └── proto/order.proto
├── deployments/
│   ├── Dockerfile
│   └── k8s/
├── configs/
└── go.mod
```

## Senior Tips

1. Начни с монолита, выделяй сервисы по необходимости
2. Database per Service — иначе это распределённый монолит
3. Async communication где возможно — меньше coupling
4. Circuit Breaker обязателен для sync calls
5. Distributed tracing с первого дня
6. Idempotency для всех операций
