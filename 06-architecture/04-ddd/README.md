# Domain-Driven Design (DDD)

## Основные концепции

### Ubiquitous Language

Единый язык между разработчиками и бизнесом.

```go
// ❌ Технический язык
type Record struct {
    ID     int
    Data   string
    Status int  // 0, 1, 2 — что это?
}

// ✅ Ubiquitous Language
type Order struct {
    ID     OrderID
    Items  []OrderItem
    Status OrderStatus  // Pending, Confirmed, Shipped
}
```

### Bounded Context

Граница, внутри которой модель имеет определённое значение.

```
┌─────────────────┐    ┌─────────────────┐
│   Sales Context │    │ Shipping Context│
│                 │    │                 │
│  Customer       │    │  Customer       │
│  (buyer info)   │    │  (address only) │
│                 │    │                 │
│  Product        │    │  Package        │
│  (price, desc)  │    │  (weight, size) │
└─────────────────┘    └─────────────────┘
```

## Building Blocks

### Entity

Имеет идентичность, изменяется со временем.

```go
type Order struct {
    id        OrderID  // идентичность
    items     []OrderItem
    status    OrderStatus
    createdAt time.Time
}

func (o *Order) ID() OrderID { return o.id }

func (o *Order) AddItem(item OrderItem) error {
    if o.status != OrderStatusDraft {
        return ErrOrderNotEditable
    }
    o.items = append(o.items, item)
    return nil
}
```

### Value Object

Определяется значением, immutable.

```go
type Money struct {
    amount   int64  // в копейках
    currency string
}

func NewMoney(amount int64, currency string) Money {
    return Money{amount: amount, currency: currency}
}

func (m Money) Add(other Money) (Money, error) {
    if m.currency != other.currency {
        return Money{}, ErrCurrencyMismatch
    }
    return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

func (m Money) Equals(other Money) bool {
    return m.amount == other.amount && m.currency == other.currency
}
```

### Aggregate

Кластер сущностей с единой точкой входа (Aggregate Root).

```go
// Order — Aggregate Root
type Order struct {
    id     OrderID
    items  []OrderItem  // внутренние сущности
    status OrderStatus
}

// Все изменения через Aggregate Root
func (o *Order) AddItem(productID ProductID, qty int, price Money) error {
    if o.status != OrderStatusDraft {
        return ErrOrderNotEditable
    }
    
    item := OrderItem{
        productID: productID,
        quantity:  qty,
        price:     price,
    }
    
    o.items = append(o.items, item)
    return nil
}

func (o *Order) Confirm() error {
    if len(o.items) == 0 {
        return ErrEmptyOrder
    }
    o.status = OrderStatusConfirmed
    return nil
}
```

### Repository

Абстракция хранилища для Aggregate.

```go
type OrderRepository interface {
    NextID() OrderID
    Save(order *Order) error
    FindByID(id OrderID) (*Order, error)
    FindByCustomer(customerID CustomerID) ([]*Order, error)
}
```

### Domain Service

Логика, не принадлежащая конкретной сущности.

```go
type PricingService struct {
    discountRepo DiscountRepository
}

func (s *PricingService) CalculateTotal(order *Order, customer *Customer) (Money, error) {
    total := Money{}
    
    for _, item := range order.Items() {
        itemTotal := item.Price().Multiply(item.Quantity())
        total = total.Add(itemTotal)
    }
    
    discount, _ := s.discountRepo.FindForCustomer(customer.ID())
    if discount != nil {
        total = discount.Apply(total)
    }
    
    return total, nil
}
```

### Domain Event

Факт, произошедший в домене.

```go
type DomainEvent interface {
    OccurredAt() time.Time
}

type OrderConfirmed struct {
    OrderID    OrderID
    CustomerID CustomerID
    Total      Money
    occurredAt time.Time
}

func (e OrderConfirmed) OccurredAt() time.Time { return e.occurredAt }

// Aggregate генерирует события
type Order struct {
    // ...
    events []DomainEvent
}

func (o *Order) Confirm() error {
    // ...
    o.events = append(o.events, OrderConfirmed{
        OrderID:    o.id,
        occurredAt: time.Now(),
    })
    return nil
}

func (o *Order) PullEvents() []DomainEvent {
    events := o.events
    o.events = nil
    return events
}
```

### Factory

Создание сложных Aggregate.

```go
type OrderFactory struct {
    repo OrderRepository
}

func (f *OrderFactory) CreateOrder(customerID CustomerID, items []CreateOrderItem) (*Order, error) {
    order := &Order{
        id:        f.repo.NextID(),
        customerID: customerID,
        status:    OrderStatusDraft,
        createdAt: time.Now(),
    }
    
    for _, item := range items {
        if err := order.AddItem(item.ProductID, item.Quantity, item.Price); err != nil {
            return nil, err
        }
    }
    
    return order, nil
}
```

## Структура проекта

```
internal/
├── domain/
│   ├── order/
│   │   ├── order.go          # Aggregate Root
│   │   ├── order_item.go     # Entity
│   │   ├── money.go          # Value Object
│   │   ├── repository.go     # Interface
│   │   ├── events.go         # Domain Events
│   │   └── service.go        # Domain Service
│   └── customer/
│       └── ...
├── application/              # Use Cases
│   └── order_service.go
└── infrastructure/
    └── postgres/
        └── order_repo.go
```

## Senior Tips

1. Aggregate — граница транзакции
2. Ссылки между Aggregate только по ID
3. Value Objects immutable — возвращай новый объект
4. Domain Events для связи между Bounded Contexts
5. Не все проекты требуют DDD — оценивай сложность домена
