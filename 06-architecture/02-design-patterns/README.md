# Design Patterns в Go

## Creational (Порождающие)

### Singleton

```go
var (
    instance *Database
    once     sync.Once
)

func GetDB() *Database {
    once.Do(func() {
        instance = &Database{}
    })
    return instance
}
```

### Factory

```go
type Storage interface {
    Save(data []byte) error
}

func NewStorage(typ string) Storage {
    switch typ {
    case "s3":
        return &S3Storage{}
    case "local":
        return &LocalStorage{}
    default:
        return &LocalStorage{}
    }
}
```

### Builder

```go
type Server struct {
    host    string
    port    int
    timeout time.Duration
}

type ServerBuilder struct {
    server Server
}

func NewServerBuilder() *ServerBuilder {
    return &ServerBuilder{}
}

func (b *ServerBuilder) Host(h string) *ServerBuilder {
    b.server.host = h
    return b
}

func (b *ServerBuilder) Port(p int) *ServerBuilder {
    b.server.port = p
    return b
}

func (b *ServerBuilder) Build() Server {
    return b.server
}

// Использование
server := NewServerBuilder().Host("localhost").Port(8080).Build()
```

### Functional Options (идиоматичный Go)

```go
type Server struct {
    host    string
    port    int
    timeout time.Duration
}

type Option func(*Server)

func WithHost(h string) Option {
    return func(s *Server) { s.host = h }
}

func WithPort(p int) Option {
    return func(s *Server) { s.port = p }
}

func WithTimeout(t time.Duration) Option {
    return func(s *Server) { s.timeout = t }
}

func NewServer(opts ...Option) *Server {
    s := &Server{
        host:    "localhost",
        port:    8080,
        timeout: 30 * time.Second,
    }
    for _, opt := range opts {
        opt(s)
    }
    return s
}

// Использование
server := NewServer(WithHost("0.0.0.0"), WithPort(9000))
```

## Structural (Структурные)

### Adapter

```go
// Старый интерфейс
type OldPrinter interface {
    PrintOld(s string)
}

// Новый интерфейс
type NewPrinter interface {
    PrintNew(s string)
}

// Адаптер
type PrinterAdapter struct {
    old OldPrinter
}

func (a *PrinterAdapter) PrintNew(s string) {
    a.old.PrintOld(s)
}
```

### Decorator

```go
type Notifier interface {
    Send(msg string) error
}

type EmailNotifier struct{}
func (e *EmailNotifier) Send(msg string) error { /* email */ }

// Декоратор — добавляет логирование
type LoggingNotifier struct {
    wrapped Notifier
    logger  *log.Logger
}

func (l *LoggingNotifier) Send(msg string) error {
    l.logger.Printf("Sending: %s", msg)
    return l.wrapped.Send(msg)
}

// Использование
notifier := &LoggingNotifier{
    wrapped: &EmailNotifier{},
    logger:  log.Default(),
}
```

### Facade

```go
// Сложная подсистема
type CPU struct{}
func (c *CPU) Freeze() {}
func (c *CPU) Execute() {}

type Memory struct{}
func (m *Memory) Load(addr int64, data []byte) {}

// Фасад
type Computer struct {
    cpu    *CPU
    memory *Memory
}

func (c *Computer) Start() {
    c.cpu.Freeze()
    c.memory.Load(0, bootData)
    c.cpu.Execute()
}
```

## Behavioral (Поведенческие)

### Strategy

```go
type PaymentStrategy interface {
    Pay(amount float64) error
}

type CreditCard struct{}
func (c *CreditCard) Pay(amount float64) error { /* ... */ }

type PayPal struct{}
func (p *PayPal) Pay(amount float64) error { /* ... */ }

type Checkout struct {
    strategy PaymentStrategy
}

func (c *Checkout) Process(amount float64) error {
    return c.strategy.Pay(amount)
}
```

### Observer (через каналы)

```go
type EventBus struct {
    subscribers map[string][]chan Event
    mu          sync.RWMutex
}

func (b *EventBus) Subscribe(topic string) <-chan Event {
    b.mu.Lock()
    defer b.mu.Unlock()
    
    ch := make(chan Event, 10)
    b.subscribers[topic] = append(b.subscribers[topic], ch)
    return ch
}

func (b *EventBus) Publish(topic string, event Event) {
    b.mu.RLock()
    defer b.mu.RUnlock()
    
    for _, ch := range b.subscribers[topic] {
        select {
        case ch <- event:
        default: // не блокируем если подписчик медленный
        }
    }
}
```

### Chain of Responsibility (Middleware)

```go
type Handler func(ctx context.Context, req Request) Response

type Middleware func(Handler) Handler

func Logging(next Handler) Handler {
    return func(ctx context.Context, req Request) Response {
        log.Printf("Request: %v", req)
        return next(ctx, req)
    }
}

func Auth(next Handler) Handler {
    return func(ctx context.Context, req Request) Response {
        if !isAuthorized(req) {
            return Response{Error: "unauthorized"}
        }
        return next(ctx, req)
    }
}

// Использование
handler := Logging(Auth(finalHandler))
```

## Senior Tips

1. Functional Options — идиоматичный паттерн для Go
2. Middleware chain — стандарт для HTTP
3. Каналы заменяют Observer
4. Интерфейсы заменяют абстрактные классы
5. Не усложняй — паттерн нужен когда есть проблема
