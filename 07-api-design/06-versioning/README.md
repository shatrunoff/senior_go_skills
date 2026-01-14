# API Versioning

## Стратегии

### 1. URL Path (рекомендуется)

```
GET /api/v1/users
GET /api/v2/users
```

```go
func main() {
    r := chi.NewRouter()
    
    r.Route("/api/v1", func(r chi.Router) {
        r.Mount("/users", v1.UserRoutes())
    })
    
    r.Route("/api/v2", func(r chi.Router) {
        r.Mount("/users", v2.UserRoutes())
    })
}
```

### 2. Header

```
GET /users
Accept: application/vnd.api+json; version=1
```

```go
func VersionMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        version := "1"  // default
        
        accept := r.Header.Get("Accept")
        if strings.Contains(accept, "version=2") {
            version = "2"
        }
        
        // Или кастомный header
        if v := r.Header.Get("X-API-Version"); v != "" {
            version = v
        }
        
        ctx := context.WithValue(r.Context(), apiVersionKey, version)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

### 3. Query Parameter

```
GET /users?version=1
```

## Структура проекта

```
internal/
├── api/
│   ├── v1/
│   │   ├── handler.go
│   │   ├── request.go
│   │   └── response.go
│   └── v2/
│       ├── handler.go
│       ├── request.go
│       └── response.go
└── domain/
    └── user.go  # общий домен
```

## Backward Compatibility

### Добавление полей (безопасно)

```go
// v1
type UserResponse struct {
    ID    string `json:"id"`
    Name  string `json:"name"`
}

// v1.1 — добавили поле (backward compatible)
type UserResponse struct {
    ID    string `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email,omitempty"`  // новое поле
}
```

### Удаление полей (breaking change → новая версия)

```go
// v1
type UserResponse struct {
    ID       string `json:"id"`
    Name     string `json:"name"`
    Password string `json:"password"`  // удаляем
}

// v2
type UserResponse struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}
```

### Изменение типа (breaking change)

```go
// v1
type OrderResponse struct {
    Total float64 `json:"total"`  // число
}

// v2
type OrderResponse struct {
    Total Money `json:"total"`  // объект
}

type Money struct {
    Amount   int64  `json:"amount"`
    Currency string `json:"currency"`
}
```

## Deprecation

```go
func DeprecatedMiddleware(deprecatedAt, sunsetAt time.Time) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("Deprecation", deprecatedAt.Format(time.RFC1123))
            w.Header().Set("Sunset", sunsetAt.Format(time.RFC1123))
            w.Header().Set("Link", `</api/v2/users>; rel="successor-version"`)
            
            next.ServeHTTP(w, r)
        })
    }
}

// Использование
r.Route("/api/v1", func(r chi.Router) {
    r.Use(DeprecatedMiddleware(
        time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
        time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
    ))
    r.Mount("/users", v1.UserRoutes())
})
```

## gRPC Versioning

```protobuf
// api/proto/user/v1/user.proto
syntax = "proto3";
package user.v1;

service UserService {
    rpc GetUser(GetUserRequest) returns (User);
}

// api/proto/user/v2/user.proto
syntax = "proto3";
package user.v2;

service UserService {
    rpc GetUser(GetUserRequest) returns (User);
}
```

```go
// Регистрация обеих версий
pb1.RegisterUserServiceServer(server, &v1Server{})
pb2.RegisterUserServiceServer(server, &v2Server{})
```

## Конвертация между версиями

```go
// internal/api/v2/converter.go
func toV2Response(user *domain.User) *v2.UserResponse {
    return &v2.UserResponse{
        ID:        user.ID,
        FullName:  user.FirstName + " " + user.LastName,  // новый формат
        Email:     user.Email,
        CreatedAt: user.CreatedAt.Format(time.RFC3339),
    }
}

// internal/api/v1/converter.go
func toV1Response(user *domain.User) *v1.UserResponse {
    return &v1.UserResponse{
        ID:   user.ID,
        Name: user.FirstName,  // старый формат
    }
}
```

## Senior Tips

1. URL versioning — самый простой и явный
2. Мажорная версия только при breaking changes
3. Поддерживай минимум 2 версии одновременно
4. Документируй deprecation заранее (6+ месяцев)
5. Sunset header для даты отключения
6. Логируй использование deprecated версий
