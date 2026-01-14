# Clean Architecture

## Концепция

Слои зависимостей направлены внутрь. Внутренние слои не знают о внешних.

```
┌─────────────────────────────────────────┐
│           Frameworks & Drivers          │  ← HTTP, DB, UI
│  ┌───────────────────────────────────┐  │
│  │            Adapters               │  │  ← Controllers, Gateways
│  │  ┌─────────────────────────────┐  │  │
│  │  │        Use Cases            │  │  │  ← Application Business Rules
│  │  │  ┌───────────────────────┐  │  │  │
│  │  │  │       Entities        │  │  │  │  ← Enterprise Business Rules
│  │  │  └───────────────────────┘  │  │  │
│  │  └─────────────────────────────┘  │  │
│  └───────────────────────────────────┘  │
└─────────────────────────────────────────┘
```

## Структура проекта

```
project/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── domain/           # Entities
│   │   ├── user.go
│   │   └── order.go
│   ├── usecase/          # Use Cases
│   │   ├── user_usecase.go
│   │   └── order_usecase.go
│   ├── repository/       # Interfaces
│   │   ├── user_repository.go
│   │   └── order_repository.go
│   └── delivery/         # Adapters
│       ├── http/
│       │   └── handler.go
│       └── grpc/
│           └── server.go
├── pkg/
│   └── postgres/         # Infrastructure
│       └── user_repo.go
└── go.mod
```

## Слои

### 1. Domain (Entities)

Бизнес-сущности, не зависят ни от чего.

```go
// internal/domain/user.go
package domain

type User struct {
    ID        int64
    Email     string
    Name      string
    CreatedAt time.Time
}

func (u *User) Validate() error {
    if u.Email == "" {
        return errors.New("email required")
    }
    return nil
}
```

### 2. Repository Interfaces

Определяются в domain/usecase, реализуются снаружи.

```go
// internal/repository/user_repository.go
package repository

type UserRepository interface {
    GetByID(ctx context.Context, id int64) (*domain.User, error)
    GetByEmail(ctx context.Context, email string) (*domain.User, error)
    Create(ctx context.Context, user *domain.User) error
    Update(ctx context.Context, user *domain.User) error
    Delete(ctx context.Context, id int64) error
}
```

### 3. Use Cases

Бизнес-логика приложения.

```go
// internal/usecase/user_usecase.go
package usecase

type UserUseCase struct {
    repo    repository.UserRepository
    hasher  PasswordHasher
    timeout time.Duration
}

func NewUserUseCase(repo repository.UserRepository, h PasswordHasher) *UserUseCase {
    return &UserUseCase{repo: repo, hasher: h, timeout: 5 * time.Second}
}

func (uc *UserUseCase) Register(ctx context.Context, email, password, name string) (*domain.User, error) {
    ctx, cancel := context.WithTimeout(ctx, uc.timeout)
    defer cancel()
    
    existing, _ := uc.repo.GetByEmail(ctx, email)
    if existing != nil {
        return nil, ErrUserExists
    }
    
    user := &domain.User{
        Email: email,
        Name:  name,
    }
    
    if err := user.Validate(); err != nil {
        return nil, err
    }
    
    if err := uc.repo.Create(ctx, user); err != nil {
        return nil, err
    }
    
    return user, nil
}
```

### 4. Adapters (Delivery)

HTTP handlers, gRPC servers, CLI.

```go
// internal/delivery/http/handler.go
package http

type UserHandler struct {
    useCase *usecase.UserUseCase
}

func NewUserHandler(uc *usecase.UserUseCase) *UserHandler {
    return &UserHandler{useCase: uc}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
    var req RegisterRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    user, err := h.useCase.Register(r.Context(), req.Email, req.Password, req.Name)
    if err != nil {
        // handle error
        return
    }
    
    json.NewEncoder(w).Encode(user)
}
```

### 5. Infrastructure

Конкретные реализации репозиториев.

```go
// pkg/postgres/user_repo.go
package postgres

type UserRepo struct {
    db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
    return &UserRepo{db: db}
}

func (r *UserRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
    var user domain.User
    err := r.db.QueryRowContext(ctx,
        "SELECT id, email, name, created_at FROM users WHERE id = $1", id,
    ).Scan(&user.ID, &user.Email, &user.Name, &user.CreatedAt)
    
    if err == sql.ErrNoRows {
        return nil, repository.ErrNotFound
    }
    return &user, err
}
```

## Dependency Injection

```go
// cmd/api/main.go
func main() {
    db := postgres.Connect()
    
    // Infrastructure
    userRepo := postgres.NewUserRepo(db)
    hasher := bcrypt.NewHasher()
    
    // Use Cases
    userUC := usecase.NewUserUseCase(userRepo, hasher)
    
    // Delivery
    userHandler := http.NewUserHandler(userUC)
    
    // Router
    r := chi.NewRouter()
    r.Post("/users", userHandler.Register)
    
    http.ListenAndServe(":8080", r)
}
```

## Senior Tips

1. Domain не импортирует ничего из других слоёв
2. Use Cases зависят только от интерфейсов
3. Интерфейсы определяет потребитель
4. Тестируй Use Cases с моками репозиториев
5. Не усложняй для маленьких проектов
