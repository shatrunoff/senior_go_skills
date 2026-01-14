# API Design

## REST

### Принципы

- Ресурсы (существительные): `/users`, `/orders`
- HTTP методы (глаголы): GET, POST, PUT, PATCH, DELETE
- Stateless
- HATEOAS (опционально)

### Endpoints

```
GET    /users          # список
GET    /users/{id}     # один ресурс
POST   /users          # создать
PUT    /users/{id}     # заменить полностью
PATCH  /users/{id}     # частичное обновление
DELETE /users/{id}     # удалить

# Вложенные ресурсы
GET    /users/{id}/orders
POST   /users/{id}/orders

# Действия (когда CRUD не подходит)
POST   /orders/{id}/confirm
POST   /orders/{id}/cancel
```

### HTTP статусы

```
200 OK              # успех
201 Created         # создано (POST)
204 No Content      # успех без тела (DELETE)
400 Bad Request     # ошибка клиента
401 Unauthorized    # не аутентифицирован
403 Forbidden       # нет прав
404 Not Found       # не найдено
409 Conflict        # конфликт (duplicate)
422 Unprocessable   # валидация
429 Too Many Requests
500 Internal Error  # ошибка сервера
```

### Пагинация

```go
// Query params
GET /users?page=2&per_page=20
GET /users?offset=20&limit=20
GET /users?cursor=abc123&limit=20

// Response
type ListResponse struct {
    Data       []User `json:"data"`
    Pagination struct {
        Total      int    `json:"total"`
        Page       int    `json:"page"`
        PerPage    int    `json:"per_page"`
        NextCursor string `json:"next_cursor,omitempty"`
    } `json:"pagination"`
}
```

### Фильтрация и сортировка

```
GET /users?status=active&role=admin
GET /users?sort=created_at&order=desc
GET /users?fields=id,name,email  # sparse fieldsets
```

### Версионирование

```
# URL path (рекомендуется)
/api/v1/users
/api/v2/users

# Header
Accept: application/vnd.api+json; version=1

# Query param
/users?version=1
```

### Error Response

```go
type ErrorResponse struct {
    Error struct {
        Code    string            `json:"code"`
        Message string            `json:"message"`
        Details map[string]string `json:"details,omitempty"`
    } `json:"error"`
}

// Пример
{
    "error": {
        "code": "VALIDATION_ERROR",
        "message": "Invalid input",
        "details": {
            "email": "invalid format",
            "age": "must be positive"
        }
    }
}
```

## gRPC

### Proto файл

```protobuf
syntax = "proto3";
package order.v1;

service OrderService {
    rpc CreateOrder(CreateOrderRequest) returns (Order);
    rpc GetOrder(GetOrderRequest) returns (Order);
    rpc ListOrders(ListOrdersRequest) returns (ListOrdersResponse);
    rpc StreamOrders(StreamOrdersRequest) returns (stream Order);
}

message Order {
    string id = 1;
    string customer_id = 2;
    repeated OrderItem items = 3;
    OrderStatus status = 4;
    google.protobuf.Timestamp created_at = 5;
}

message CreateOrderRequest {
    string customer_id = 1;
    repeated OrderItem items = 2;
}

enum OrderStatus {
    ORDER_STATUS_UNSPECIFIED = 0;
    ORDER_STATUS_PENDING = 1;
    ORDER_STATUS_CONFIRMED = 2;
    ORDER_STATUS_SHIPPED = 3;
}
```

### Server

```go
type orderServer struct {
    pb.UnimplementedOrderServiceServer
    service *OrderService
}

func (s *orderServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
    order, err := s.service.Create(ctx, req.CustomerId, req.Items)
    if err != nil {
        return nil, status.Error(codes.Internal, err.Error())
    }
    return toProto(order), nil
}

func (s *orderServer) StreamOrders(req *pb.StreamOrdersRequest, stream pb.OrderService_StreamOrdersServer) error {
    orders := s.service.Subscribe(req.CustomerId)
    for order := range orders {
        if err := stream.Send(toProto(order)); err != nil {
            return err
        }
    }
    return nil
}
```

### Client

```go
conn, _ := grpc.Dial("localhost:50051", grpc.WithInsecure())
client := pb.NewOrderServiceClient(conn)

order, err := client.CreateOrder(ctx, &pb.CreateOrderRequest{
    CustomerId: "123",
})
```

### gRPC vs REST

| | REST | gRPC |
|---|------|------|
| Протокол | HTTP/1.1 | HTTP/2 |
| Формат | JSON | Protobuf |
| Контракт | OpenAPI (опц.) | Proto (обяз.) |
| Streaming | Нет | Да |
| Browser | Да | Через proxy |
| Скорость | Медленнее | Быстрее |

## GraphQL

```graphql
type Query {
    user(id: ID!): User
    users(filter: UserFilter, limit: Int): [User!]!
}

type Mutation {
    createUser(input: CreateUserInput!): User!
    updateUser(id: ID!, input: UpdateUserInput!): User!
}

type User {
    id: ID!
    name: String!
    email: String!
    orders: [Order!]!
}

input CreateUserInput {
    name: String!
    email: String!
}
```

```go
// Resolver
type Resolver struct {
    userService *UserService
}

func (r *Resolver) User(ctx context.Context, args struct{ ID string }) (*UserResolver, error) {
    user, err := r.userService.GetByID(ctx, args.ID)
    if err != nil {
        return nil, err
    }
    return &UserResolver{user}, nil
}
```

## API Best Practices

### Idempotency

```go
// Idempotency key для POST
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
    idempotencyKey := r.Header.Get("Idempotency-Key")
    
    // Проверить кэш
    if cached, ok := h.cache.Get(idempotencyKey); ok {
        json.NewEncoder(w).Encode(cached)
        return
    }
    
    order := h.service.Create(...)
    
    // Сохранить в кэш
    h.cache.Set(idempotencyKey, order, 24*time.Hour)
    
    json.NewEncoder(w).Encode(order)
}
```

### Rate Limiting

```go
type RateLimiter struct {
    requests map[string][]time.Time
    limit    int
    window   time.Duration
    mu       sync.Mutex
}

func (rl *RateLimiter) Allow(key string) bool {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    
    now := time.Now()
    windowStart := now.Add(-rl.window)
    
    // Удалить старые
    var valid []time.Time
    for _, t := range rl.requests[key] {
        if t.After(windowStart) {
            valid = append(valid, t)
        }
    }
    
    if len(valid) >= rl.limit {
        return false
    }
    
    rl.requests[key] = append(valid, now)
    return true
}
```

## Senior Tips

1. REST для public API, gRPC для internal
2. Версионируй API с первого дня
3. Idempotency keys для мутаций
4. Rate limiting обязателен
5. Документация: OpenAPI для REST, proto для gRPC
6. Backward compatibility — не ломай клиентов
