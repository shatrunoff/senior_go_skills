# Коммуникация между сервисами

## Synchronous (Request/Response)

### HTTP/REST

```go
// Client
func (c *UserClient) GetUser(ctx context.Context, id string) (*User, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/users/"+id, nil)
    
    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    if resp.StatusCode == http.StatusNotFound {
        return nil, ErrUserNotFound
    }
    
    var user User
    json.NewDecoder(resp.Body).Decode(&user)
    return &user, nil
}
```

### gRPC

```go
// Client
func (c *OrderClient) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    
    return c.client.CreateOrder(ctx, req)
}
```

## Asynchronous (Events/Messages)

### Event-Driven

```
┌─────────┐    OrderCreated    ┌─────────┐
│ Orders  │ ─────────────────► │ Message │
│ Service │                    │  Broker │
└─────────┘                    └────┬────┘
                                    │
                    ┌───────────────┼───────────────┐
                    ▼               ▼               ▼
              ┌──────────┐   ┌──────────┐   ┌──────────┐
              │ Payments │   │ Shipping │   │  Email   │
              └──────────┘   └──────────┘   └──────────┘
```

### Kafka Producer

```go
type EventPublisher struct {
    producer *kafka.Producer
    topic    string
}

func (p *EventPublisher) Publish(ctx context.Context, event Event) error {
    data, _ := json.Marshal(event)
    
    msg := &kafka.Message{
        TopicPartition: kafka.TopicPartition{Topic: &p.topic},
        Key:            []byte(event.AggregateID()),
        Value:          data,
        Headers: []kafka.Header{
            {Key: "event_type", Value: []byte(event.Type())},
            {Key: "trace_id", Value: []byte(getTraceID(ctx))},
        },
    }
    
    return p.producer.Produce(msg, nil)
}
```

### Kafka Consumer

```go
func (c *Consumer) Start(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return nil
        default:
            msg, err := c.consumer.ReadMessage(time.Second)
            if err != nil {
                continue
            }
            
            if err := c.handleMessage(ctx, msg); err != nil {
                c.handleError(msg, err)
            }
        }
    }
}

func (c *Consumer) handleMessage(ctx context.Context, msg *kafka.Message) error {
    eventType := getHeader(msg, "event_type")
    
    switch eventType {
    case "OrderCreated":
        var event OrderCreatedEvent
        json.Unmarshal(msg.Value, &event)
        return c.handler.HandleOrderCreated(ctx, event)
    }
    return nil
}
```

## Паттерны

### Request/Reply через очередь

```go
// Sender
func (c *Client) Request(ctx context.Context, req Request) (*Response, error) {
    replyTo := uuid.New().String()
    replyCh := c.createReplyChannel(replyTo)
    defer c.deleteReplyChannel(replyTo)
    
    msg := Message{
        Body:    req,
        ReplyTo: replyTo,
    }
    c.publish(msg)
    
    select {
    case reply := <-replyCh:
        return &reply, nil
    case <-ctx.Done():
        return nil, ctx.Err()
    }
}
```

### Saga (распределённые транзакции)

```go
type OrderSaga struct {
    steps []SagaStep
}

type SagaStep struct {
    Execute    func(ctx context.Context) error
    Compensate func(ctx context.Context) error
}

func (s *OrderSaga) Run(ctx context.Context) error {
    var completed []SagaStep
    
    for _, step := range s.steps {
        if err := step.Execute(ctx); err != nil {
            // Rollback
            for i := len(completed) - 1; i >= 0; i-- {
                completed[i].Compensate(ctx)
            }
            return err
        }
        completed = append(completed, step)
    }
    
    return nil
}

// Использование
saga := &OrderSaga{
    steps: []SagaStep{
        {Execute: createOrder, Compensate: cancelOrder},
        {Execute: reserveInventory, Compensate: releaseInventory},
        {Execute: processPayment, Compensate: refundPayment},
    },
}
```

### Outbox Pattern

```go
// Атомарно сохраняем сущность и событие
func (r *OrderRepo) Save(ctx context.Context, order *Order, events []Event) error {
    tx, _ := r.db.BeginTx(ctx, nil)
    defer tx.Rollback()
    
    // Сохранить order
    _, err := tx.ExecContext(ctx, "INSERT INTO orders ...", order)
    if err != nil {
        return err
    }
    
    // Сохранить события в outbox
    for _, event := range events {
        data, _ := json.Marshal(event)
        _, err := tx.ExecContext(ctx,
            "INSERT INTO outbox (event_type, payload) VALUES ($1, $2)",
            event.Type(), data,
        )
        if err != nil {
            return err
        }
    }
    
    return tx.Commit()
}

// Отдельный процесс публикует из outbox
func (p *OutboxProcessor) Process(ctx context.Context) {
    rows, _ := p.db.QueryContext(ctx, "SELECT * FROM outbox WHERE published = false")
    for rows.Next() {
        var event OutboxEvent
        rows.Scan(&event)
        
        p.publisher.Publish(event)
        p.db.ExecContext(ctx, "UPDATE outbox SET published = true WHERE id = $1", event.ID)
    }
}
```

## Sync vs Async

| Sync | Async |
|------|-------|
| Простая отладка | Сложная отладка |
| Каскадные падения | Изоляция сбоев |
| Latency складывается | Низкая latency |
| Сильная связанность | Слабая связанность |

## Senior Tips

1. Async по умолчанию, sync когда нужен ответ сразу
2. Idempotency для всех операций
3. Outbox pattern для гарантии доставки
4. Dead Letter Queue для failed messages
5. Correlation ID для трассировки
