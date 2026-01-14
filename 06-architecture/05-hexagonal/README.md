# Hexagonal Architecture (Ports & Adapters)

## Концепция

Приложение в центре, взаимодействует с внешним миром через порты и адаптеры.

```
                    ┌─────────────────┐
                    │   HTTP Adapter  │
                    └────────┬────────┘
                             │
┌─────────────┐    ┌─────────▼─────────┐    ┌─────────────┐
│  CLI        │───►│                   │◄───│  PostgreSQL │
│  Adapter    │    │    Application    │    │  Adapter    │
└─────────────┘    │      Core         │    └─────────────┘
                   │                   │
┌─────────────┐    │   ┌───────────┐   │    ┌─────────────┐
│  gRPC       │───►│   │  Domain   │   │◄───│  Redis      │
│  Adapter    │    │   └───────────┘   │    │  Adapter    │
└─────────────┘    └───────────────────┘    └─────────────┘
                             ▲
                    ┌────────┴────────┐
                    │  Message Queue  │
                    │     Adapter     │
                    └─────────────────┘
```

## Ports (Порты)

Интерфейсы, определённые приложением.

### Primary Ports (Driving)

Входные точки — как внешний мир вызывает приложение.

```go
// port/input/order_service.go
package input

type OrderService interface {
    CreateOrder(ctx context.Context, cmd CreateOrderCommand) (*Order, error)
    GetOrder(ctx context.Context, id OrderID) (*Order, error)
    ConfirmOrder(ctx context.Context, id OrderID) error
}

type CreateOrderCommand struct {
    CustomerID CustomerID
    Items      []OrderItemDTO
}
```

### Secondary Ports (Driven)

Выходные точки — что приложению нужно от внешнего мира.

```go
// port/output/order_repository.go
package output

type OrderRepository interface {
    Save(ctx context.Context, order *Order) error
    FindByID(ctx context.Context, id OrderID) (*Order, error)
}

// port/output/payment_gateway.go
type PaymentGateway interface {
    Charge(ctx context.Context, amount Money, card CardInfo) (*Payment, error)
}

// port/output/notification_sender.go
type NotificationSender interface {
    SendOrderConfirmation(ctx context.Context, order *Order) error
}
```

## Adapters (Адаптеры)

Реализации портов.

### Primary Adapters (Driving)

```go
// adapter/input/http/order_handler.go
package http

type OrderHandler struct {
    service input.OrderService
}

func NewOrderHandler(s input.OrderService) *OrderHandler {
    return &OrderHandler{service: s}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
    var req CreateOrderRequest
    json.NewDecoder(r.Body).Decode(&req)
    
    cmd := input.CreateOrderCommand{
        CustomerID: req.CustomerID,
        Items:      req.Items,
    }
    
    order, err := h.service.CreateOrder(r.Context(), cmd)
    if err != nil {
        // handle error
        return
    }
    
    json.NewEncoder(w).Encode(order)
}
```

```go
// adapter/input/grpc/order_server.go
package grpc

type OrderServer struct {
    service input.OrderService
    pb.UnimplementedOrderServiceServer
}

func (s *OrderServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
    cmd := input.CreateOrderCommand{
        CustomerID: domain.CustomerID(req.CustomerId),
    }
    
    order, err := s.service.CreateOrder(ctx, cmd)
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }
    
    return toProto(order), nil
}
```

### Secondary Adapters (Driven)

```go
// adapter/output/postgres/order_repository.go
package postgres

type OrderRepository struct {
    db *sql.DB
}

func (r *OrderRepository) Save(ctx context.Context, order *domain.Order) error {
    _, err := r.db.ExecContext(ctx,
        "INSERT INTO orders (id, customer_id, status) VALUES ($1, $2, $3)",
        order.ID(), order.CustomerID(), order.Status(),
    )
    return err
}

func (r *OrderRepository) FindByID(ctx context.Context, id domain.OrderID) (*domain.Order, error) {
    // ...
}
```

```go
// adapter/output/stripe/payment_gateway.go
package stripe

type PaymentGateway struct {
    client *stripe.Client
}

func (g *PaymentGateway) Charge(ctx context.Context, amount domain.Money, card domain.CardInfo) (*domain.Payment, error) {
    charge, err := g.client.Charges.New(&stripe.ChargeParams{
        Amount:   stripe.Int64(amount.Cents()),
        Currency: stripe.String(amount.Currency()),
    })
    if err != nil {
        return nil, err
    }
    
    return &domain.Payment{ID: charge.ID}, nil
}
```

## Application Core

```go
// application/order_service.go
package application

type OrderService struct {
    repo     output.OrderRepository
    payment  output.PaymentGateway
    notifier output.NotificationSender
}

func NewOrderService(
    repo output.OrderRepository,
    payment output.PaymentGateway,
    notifier output.NotificationSender,
) *OrderService {
    return &OrderService{repo: repo, payment: payment, notifier: notifier}
}

func (s *OrderService) CreateOrder(ctx context.Context, cmd input.CreateOrderCommand) (*domain.Order, error) {
    order := domain.NewOrder(cmd.CustomerID)
    
    for _, item := range cmd.Items {
        order.AddItem(item.ProductID, item.Quantity, item.Price)
    }
    
    if err := s.repo.Save(ctx, order); err != nil {
        return nil, err
    }
    
    return order, nil
}

func (s *OrderService) ConfirmOrder(ctx context.Context, id domain.OrderID) error {
    order, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return err
    }
    
    if err := order.Confirm(); err != nil {
        return err
    }
    
    if err := s.repo.Save(ctx, order); err != nil {
        return err
    }
    
    s.notifier.SendOrderConfirmation(ctx, order)
    
    return nil
}
```

## Структура проекта

```
project/
├── cmd/
│   └── api/main.go
├── internal/
│   ├── domain/              # Business entities
│   │   └── order.go
│   ├── port/
│   │   ├── input/           # Primary ports
│   │   │   └── order_service.go
│   │   └── output/          # Secondary ports
│   │       ├── order_repository.go
│   │       └── payment_gateway.go
│   ├── application/         # Use cases (implements input ports)
│   │   └── order_service.go
│   └── adapter/
│       ├── input/           # Primary adapters
│       │   ├── http/
│       │   └── grpc/
│       └── output/          # Secondary adapters
│           ├── postgres/
│           └── stripe/
└── go.mod
```

## Senior Tips

1. Порты — интерфейсы, адаптеры — реализации
2. Application Core не зависит от адаптеров
3. Легко заменить адаптер (PostgreSQL → MongoDB)
4. Легко тестировать — мокаем secondary ports
5. Primary adapters вызывают приложение, secondary — приложение вызывает их
