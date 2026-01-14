# CQRS & Event Sourcing

## CQRS (Command Query Responsibility Segregation)

Разделение моделей для чтения и записи.

```
┌─────────────┐     ┌─────────────────┐     ┌─────────────┐
│   Client    │────►│  Command Side   │────►│  Write DB   │
└─────────────┘     │  (Domain Model) │     └─────────────┘
                    └─────────────────┘
                            │
                            ▼ Events
┌─────────────┐     ┌─────────────────┐     ┌─────────────┐
│   Client    │◄────│   Query Side    │◄────│  Read DB    │
└─────────────┘     │  (Read Model)   │     └─────────────┘
```

### Command Side

```go
// Команды
type CreateOrderCommand struct {
    CustomerID string
    Items      []OrderItemDTO
}

type ConfirmOrderCommand struct {
    OrderID string
}

// Command Handler
type OrderCommandHandler struct {
    repo OrderRepository
}

func (h *OrderCommandHandler) Handle(ctx context.Context, cmd interface{}) error {
    switch c := cmd.(type) {
    case CreateOrderCommand:
        return h.createOrder(ctx, c)
    case ConfirmOrderCommand:
        return h.confirmOrder(ctx, c)
    }
    return ErrUnknownCommand
}

func (h *OrderCommandHandler) createOrder(ctx context.Context, cmd CreateOrderCommand) error {
    order := domain.NewOrder(cmd.CustomerID)
    for _, item := range cmd.Items {
        order.AddItem(item.ProductID, item.Quantity)
    }
    return h.repo.Save(ctx, order)
}
```

### Query Side

```go
// Запросы
type GetOrderQuery struct {
    OrderID string
}

type ListOrdersQuery struct {
    CustomerID string
    Limit      int
    Offset     int
}

// Read Model (оптимизирован для чтения)
type OrderReadModel struct {
    ID           string    `json:"id"`
    CustomerName string    `json:"customer_name"`
    Items        []ItemDTO `json:"items"`
    Total        float64   `json:"total"`
    Status       string    `json:"status"`
    CreatedAt    time.Time `json:"created_at"`
}

// Query Handler
type OrderQueryHandler struct {
    db *sql.DB  // может быть отдельная read DB
}

func (h *OrderQueryHandler) GetOrder(ctx context.Context, q GetOrderQuery) (*OrderReadModel, error) {
    // Денормализованный запрос — быстро
    row := h.db.QueryRowContext(ctx, `
        SELECT o.id, c.name, o.total, o.status, o.created_at
        FROM orders_view o
        JOIN customers c ON o.customer_id = c.id
        WHERE o.id = $1
    `, q.OrderID)
    
    var order OrderReadModel
    err := row.Scan(&order.ID, &order.CustomerName, &order.Total, &order.Status, &order.CreatedAt)
    return &order, err
}
```

## Event Sourcing

Храним события, а не текущее состояние.

```
┌─────────────────────────────────────────────────────────┐
│                     Event Store                         │
├─────────────────────────────────────────────────────────┤
│ OrderCreated    { id: 1, customer: "Alice", ... }       │
│ ItemAdded       { order_id: 1, product: "Book", ... }   │
│ ItemAdded       { order_id: 1, product: "Pen", ... }    │
│ OrderConfirmed  { order_id: 1, confirmed_at: ... }      │
└─────────────────────────────────────────────────────────┘
```

### Domain Events

```go
type Event interface {
    AggregateID() string
    EventType() string
    OccurredAt() time.Time
}

type OrderCreated struct {
    OrderID    string
    CustomerID string
    occurredAt time.Time
}

func (e OrderCreated) AggregateID() string { return e.OrderID }
func (e OrderCreated) EventType() string   { return "OrderCreated" }
func (e OrderCreated) OccurredAt() time.Time { return e.occurredAt }

type ItemAdded struct {
    OrderID   string
    ProductID string
    Quantity  int
    Price     int64
    occurredAt time.Time
}

type OrderConfirmed struct {
    OrderID    string
    occurredAt time.Time
}
```

### Aggregate с Event Sourcing

```go
type Order struct {
    id         string
    customerID string
    items      []OrderItem
    status     OrderStatus
    
    changes []Event  // uncommitted events
}

// Восстановление из событий
func NewOrderFromEvents(events []Event) *Order {
    order := &Order{}
    for _, e := range events {
        order.apply(e)
    }
    return order
}

func (o *Order) apply(event Event) {
    switch e := event.(type) {
    case OrderCreated:
        o.id = e.OrderID
        o.customerID = e.CustomerID
        o.status = OrderStatusDraft
    case ItemAdded:
        o.items = append(o.items, OrderItem{
            ProductID: e.ProductID,
            Quantity:  e.Quantity,
            Price:     e.Price,
        })
    case OrderConfirmed:
        o.status = OrderStatusConfirmed
    }
}

// Команды генерируют события
func (o *Order) AddItem(productID string, qty int, price int64) error {
    if o.status != OrderStatusDraft {
        return ErrOrderNotEditable
    }
    
    event := ItemAdded{
        OrderID:   o.id,
        ProductID: productID,
        Quantity:  qty,
        Price:     price,
        occurredAt: time.Now(),
    }
    
    o.apply(event)
    o.changes = append(o.changes, event)
    return nil
}

func (o *Order) UncommittedChanges() []Event {
    return o.changes
}

func (o *Order) ClearChanges() {
    o.changes = nil
}
```

### Event Store

```go
type EventStore interface {
    Save(ctx context.Context, aggregateID string, events []Event, expectedVersion int) error
    Load(ctx context.Context, aggregateID string) ([]Event, error)
}

type PostgresEventStore struct {
    db *sql.DB
}

func (s *PostgresEventStore) Save(ctx context.Context, aggregateID string, events []Event, expectedVersion int) error {
    tx, _ := s.db.BeginTx(ctx, nil)
    defer tx.Rollback()
    
    // Optimistic locking
    var currentVersion int
    tx.QueryRowContext(ctx,
        "SELECT COALESCE(MAX(version), 0) FROM events WHERE aggregate_id = $1",
        aggregateID,
    ).Scan(&currentVersion)
    
    if currentVersion != expectedVersion {
        return ErrConcurrencyConflict
    }
    
    for i, event := range events {
        data, _ := json.Marshal(event)
        _, err := tx.ExecContext(ctx,
            "INSERT INTO events (aggregate_id, version, event_type, data, occurred_at) VALUES ($1, $2, $3, $4, $5)",
            aggregateID, expectedVersion+i+1, event.EventType(), data, event.OccurredAt(),
        )
        if err != nil {
            return err
        }
    }
    
    return tx.Commit()
}
```

### Projections (Read Models)

```go
type OrderProjection struct {
    db *sql.DB
}

func (p *OrderProjection) Handle(event Event) error {
    switch e := event.(type) {
    case OrderCreated:
        _, err := p.db.Exec(
            "INSERT INTO orders_view (id, customer_id, status) VALUES ($1, $2, $3)",
            e.OrderID, e.CustomerID, "draft",
        )
        return err
        
    case OrderConfirmed:
        _, err := p.db.Exec(
            "UPDATE orders_view SET status = $1 WHERE id = $2",
            "confirmed", e.OrderID,
        )
        return err
    }
    return nil
}
```

## Когда использовать

| CQRS | Event Sourcing |
|------|----------------|
| Разная нагрузка read/write | Нужен audit log |
| Сложные read модели | Нужна история изменений |
| Разные требования к масштабированию | Temporal queries |
| | Возможность replay |

## Senior Tips

1. CQRS можно без Event Sourcing
2. Event Sourcing добавляет сложность — нужна причина
3. Eventual consistency между write и read моделями
4. Snapshots для быстрого восстановления (каждые N событий)
5. Event versioning — события immutable, нужна миграция
