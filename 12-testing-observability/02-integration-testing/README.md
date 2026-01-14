# Integration Testing в Go

## Что такое интеграционные тесты?

Интеграционные тесты проверяют взаимодействие между компонентами системы:
- Сервис + База данных
- Сервис + Внешний API
- Несколько микросервисов вместе

```
┌─────────────────────────────────────────────────────────┐
│                  Integration Tests                       │
├─────────────────────────────────────────────────────────┤
│  ┌─────────┐    ┌─────────┐    ┌─────────────────────┐  │
│  │ Service │───▶│   DB    │    │  External Service   │  │
│  └─────────┘    └─────────┘    └─────────────────────┘  │
│       │              │                    │              │
│       └──────────────┴────────────────────┘              │
│                      │                                   │
│              Real connections                            │
│              Real data flow                              │
└─────────────────────────────────────────────────────────┘
```

---

## Testcontainers-go

Запуск Docker контейнеров для тестов. Идеально для БД, Redis, Kafka и т.д.

### Установка

```bash
go get github.com/testcontainers/testcontainers-go
```

### PostgreSQL

```go
package integration

import (
    "context"
    "database/sql"
    "testing"
    "time"

    "github.com/stretchr/testify/require"
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/modules/postgres"
    "github.com/testcontainers/testcontainers-go/wait"
    _ "github.com/lib/pq"
)

func TestWithPostgres(t *testing.T) {
    ctx := context.Background()

    // Запуск контейнера
    pgContainer, err := postgres.Run(ctx,
        "postgres:16-alpine",
        postgres.WithDatabase("testdb"),
        postgres.WithUsername("test"),
        postgres.WithPassword("test"),
        testcontainers.WithWaitStrategy(
            wait.ForLog("database system is ready to accept connections").
                WithOccurrence(2).
                WithStartupTimeout(5*time.Second),
        ),
    )
    require.NoError(t, err)
    defer pgContainer.Terminate(ctx)

    // Получаем connection string
    connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
    require.NoError(t, err)

    // Подключаемся
    db, err := sql.Open("postgres", connStr)
    require.NoError(t, err)
    defer db.Close()

    // Создаём таблицу
    _, err = db.ExecContext(ctx, `
        CREATE TABLE users (
            id SERIAL PRIMARY KEY,
            name VARCHAR(100) NOT NULL,
            email VARCHAR(100) UNIQUE NOT NULL
        )
    `)
    require.NoError(t, err)

    // Тестируем репозиторий
    repo := NewUserRepository(db)
    
    user, err := repo.Create(ctx, "John", "john@example.com")
    require.NoError(t, err)
    require.NotZero(t, user.ID)

    found, err := repo.GetByID(ctx, user.ID)
    require.NoError(t, err)
    require.Equal(t, "John", found.Name)
}
```

### Redis

```go
import (
    "github.com/testcontainers/testcontainers-go/modules/redis"
    "github.com/redis/go-redis/v9"
)

func TestWithRedis(t *testing.T) {
    ctx := context.Background()

    redisContainer, err := redis.Run(ctx, "redis:7-alpine")
    require.NoError(t, err)
    defer redisContainer.Terminate(ctx)

    endpoint, err := redisContainer.Endpoint(ctx, "")
    require.NoError(t, err)

    client := redis.NewClient(&redis.Options{
        Addr: endpoint,
    })
    defer client.Close()

    // Тест кэша
    cache := NewCache(client)
    
    err = cache.Set(ctx, "key", "value", time.Minute)
    require.NoError(t, err)

    val, err := cache.Get(ctx, "key")
    require.NoError(t, err)
    require.Equal(t, "value", val)
}
```

### Kafka

```go
import (
    "github.com/testcontainers/testcontainers-go/modules/kafka"
    "github.com/IBM/sarama"
)

func TestWithKafka(t *testing.T) {
    ctx := context.Background()

    kafkaContainer, err := kafka.Run(ctx, "confluentinc/confluent-local:7.5.0")
    require.NoError(t, err)
    defer kafkaContainer.Terminate(ctx)

    brokers, err := kafkaContainer.Brokers(ctx)
    require.NoError(t, err)

    // Создаём producer
    config := sarama.NewConfig()
    config.Producer.Return.Successes = true
    
    producer, err := sarama.NewSyncProducer(brokers, config)
    require.NoError(t, err)
    defer producer.Close()

    // Отправляем сообщение
    msg := &sarama.ProducerMessage{
        Topic: "test-topic",
        Value: sarama.StringEncoder("test message"),
    }
    _, _, err = producer.SendMessage(msg)
    require.NoError(t, err)
}
```

---

## Организация интеграционных тестов

### Структура проекта

```
project/
├── internal/
│   ├── repository/
│   │   ├── user.go
│   │   └── user_test.go          # unit tests
│   └── service/
│       ├── user.go
│       └── user_test.go          # unit tests
├── integration/
│   ├── repository_test.go        # integration tests
│   ├── service_test.go
│   └── testutil/
│       └── containers.go         # helpers для контейнеров
└── e2e/
    └── api_test.go               # e2e tests
```

### Build tags для разделения тестов

```go
//go:build integration

package integration

import "testing"

func TestDatabaseIntegration(t *testing.T) {
    // ...
}
```

```bash
# Только unit тесты (по умолчанию)
go test ./...

# Только интеграционные
go test -tags=integration ./integration/...

# Все тесты
go test -tags=integration ./...
```

---

## Test Suite с testify

```go
package integration

import (
    "context"
    "database/sql"
    "testing"

    "github.com/stretchr/testify/suite"
    "github.com/testcontainers/testcontainers-go/modules/postgres"
)

type UserRepositorySuite struct {
    suite.Suite
    container *postgres.PostgresContainer
    db        *sql.DB
    repo      *UserRepository
}

// Запускается один раз перед всеми тестами suite
func (s *UserRepositorySuite) SetupSuite() {
    ctx := context.Background()
    
    container, err := postgres.Run(ctx, "postgres:16-alpine",
        postgres.WithDatabase("testdb"),
        postgres.WithUsername("test"),
        postgres.WithPassword("test"),
    )
    s.Require().NoError(err)
    s.container = container

    connStr, err := container.ConnectionString(ctx, "sslmode=disable")
    s.Require().NoError(err)

    db, err := sql.Open("postgres", connStr)
    s.Require().NoError(err)
    s.db = db

    // Миграции
    s.runMigrations()
    
    s.repo = NewUserRepository(db)
}

// Запускается один раз после всех тестов suite
func (s *UserRepositorySuite) TearDownSuite() {
    if s.db != nil {
        s.db.Close()
    }
    if s.container != nil {
        s.container.Terminate(context.Background())
    }
}

// Запускается перед каждым тестом
func (s *UserRepositorySuite) SetupTest() {
    // Очистка данных перед каждым тестом
    _, err := s.db.Exec("TRUNCATE users RESTART IDENTITY CASCADE")
    s.Require().NoError(err)
}

func (s *UserRepositorySuite) TestCreateUser() {
    ctx := context.Background()
    
    user, err := s.repo.Create(ctx, "John", "john@example.com")
    
    s.Require().NoError(err)
    s.Equal("John", user.Name)
    s.NotZero(user.ID)
}

func (s *UserRepositorySuite) TestGetUserByID() {
    ctx := context.Background()
    
    // Arrange
    created, err := s.repo.Create(ctx, "Jane", "jane@example.com")
    s.Require().NoError(err)
    
    // Act
    found, err := s.repo.GetByID(ctx, created.ID)
    
    // Assert
    s.Require().NoError(err)
    s.Equal(created.ID, found.ID)
    s.Equal("Jane", found.Name)
}

func (s *UserRepositorySuite) TestGetUserByID_NotFound() {
    ctx := context.Background()
    
    _, err := s.repo.GetByID(ctx, 99999)
    
    s.ErrorIs(err, ErrUserNotFound)
}

func (s *UserRepositorySuite) runMigrations() {
    _, err := s.db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            name VARCHAR(100) NOT NULL,
            email VARCHAR(100) UNIQUE NOT NULL,
            created_at TIMESTAMP DEFAULT NOW()
        )
    `)
    s.Require().NoError(err)
}

// Запуск suite
func TestUserRepositorySuite(t *testing.T) {
    suite.Run(t, new(UserRepositorySuite))
}
```

---

## HTTP Integration Tests

### Тестирование с реальным сервером

```go
func TestAPIIntegration(t *testing.T) {
    // Setup
    db := setupTestDB(t)
    repo := NewUserRepository(db)
    service := NewUserService(repo)
    handler := NewUserHandler(service)
    
    // Запускаем тестовый сервер
    server := httptest.NewServer(handler.Router())
    defer server.Close()
    
    client := &http.Client{Timeout: 5 * time.Second}
    
    t.Run("create user", func(t *testing.T) {
        body := `{"name": "John", "email": "john@example.com"}`
        resp, err := client.Post(
            server.URL+"/users",
            "application/json",
            strings.NewReader(body),
        )
        require.NoError(t, err)
        defer resp.Body.Close()
        
        require.Equal(t, http.StatusCreated, resp.StatusCode)
        
        var user User
        err = json.NewDecoder(resp.Body).Decode(&user)
        require.NoError(t, err)
        require.NotZero(t, user.ID)
    })
    
    t.Run("get user", func(t *testing.T) {
        resp, err := client.Get(server.URL + "/users/1")
        require.NoError(t, err)
        defer resp.Body.Close()
        
        require.Equal(t, http.StatusOK, resp.StatusCode)
    })
}
```

### Тестирование внешних API с WireMock

```go
import (
    "github.com/testcontainers/testcontainers-go/modules/wiremock"
)

func TestExternalAPIIntegration(t *testing.T) {
    ctx := context.Background()

    // Запускаем WireMock
    container, err := wiremock.Run(ctx, "wiremock/wiremock:3.3.1")
    require.NoError(t, err)
    defer container.Terminate(ctx)

    // Настраиваем stub
    err = container.StubFor(ctx, wiremock.Post(wiremock.URLEqualTo("/api/payment")).
        WillReturn(
            `{"status": "success", "transaction_id": "tx123"}`,
            map[string]string{"Content-Type": "application/json"},
            200,
        ),
    )
    require.NoError(t, err)

    // Получаем URL
    baseURL, err := container.Endpoint(ctx, "")
    require.NoError(t, err)

    // Тестируем клиент
    client := NewPaymentClient(baseURL)
    result, err := client.ProcessPayment(ctx, 100.00)
    
    require.NoError(t, err)
    require.Equal(t, "success", result.Status)
}
```

---

## Database Fixtures

### Загрузка тестовых данных

```go
// testdata/users.sql
INSERT INTO users (id, name, email) VALUES
(1, 'John', 'john@example.com'),
(2, 'Jane', 'jane@example.com'),
(3, 'Bob', 'bob@example.com');
```

```go
func loadFixtures(t *testing.T, db *sql.DB, files ...string) {
    t.Helper()
    
    for _, file := range files {
        data, err := os.ReadFile(filepath.Join("testdata", file))
        require.NoError(t, err)
        
        _, err = db.Exec(string(data))
        require.NoError(t, err)
    }
}

func TestWithFixtures(t *testing.T) {
    db := setupTestDB(t)
    
    // Очистка и загрузка fixtures
    _, err := db.Exec("TRUNCATE users RESTART IDENTITY CASCADE")
    require.NoError(t, err)
    
    loadFixtures(t, db, "users.sql")
    
    // Теперь в БД есть тестовые данные
    repo := NewUserRepository(db)
    users, err := repo.List(context.Background())
    
    require.NoError(t, err)
    require.Len(t, users, 3)
}
```

### Factory pattern для тестовых данных

```go
type UserFactory struct {
    db *sql.DB
    counter int
}

func NewUserFactory(db *sql.DB) *UserFactory {
    return &UserFactory{db: db}
}

func (f *UserFactory) Create(opts ...UserOption) *User {
    f.counter++
    
    user := &User{
        Name:  fmt.Sprintf("User%d", f.counter),
        Email: fmt.Sprintf("user%d@example.com", f.counter),
    }
    
    for _, opt := range opts {
        opt(user)
    }
    
    // Insert into DB
    err := f.db.QueryRow(`
        INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id
    `, user.Name, user.Email).Scan(&user.ID)
    
    if err != nil {
        panic(err)
    }
    
    return user
}

type UserOption func(*User)

func WithName(name string) UserOption {
    return func(u *User) { u.Name = name }
}

func WithEmail(email string) UserOption {
    return func(u *User) { u.Email = email }
}

// Использование
func TestWithFactory(t *testing.T) {
    db := setupTestDB(t)
    factory := NewUserFactory(db)
    
    // Создаём тестовых пользователей
    admin := factory.Create(WithName("Admin"), WithEmail("admin@example.com"))
    user1 := factory.Create()
    user2 := factory.Create()
    
    // Тест
    repo := NewUserRepository(db)
    users, _ := repo.List(context.Background())
    require.Len(t, users, 3)
}
```

---

## Тестирование транзакций

```go
func TestTransactionRollback(t *testing.T) {
    db := setupTestDB(t)
    repo := NewUserRepository(db)
    ctx := context.Background()
    
    // Создаём пользователя
    user, err := repo.Create(ctx, "John", "john@example.com")
    require.NoError(t, err)
    
    // Начинаем транзакцию
    tx, err := db.BeginTx(ctx, nil)
    require.NoError(t, err)
    
    txRepo := NewUserRepositoryWithTx(tx)
    
    // Обновляем в транзакции
    err = txRepo.UpdateName(ctx, user.ID, "Johnny")
    require.NoError(t, err)
    
    // Проверяем в транзакции - видим изменения
    updated, _ := txRepo.GetByID(ctx, user.ID)
    require.Equal(t, "Johnny", updated.Name)
    
    // Откатываем
    tx.Rollback()
    
    // Проверяем вне транзакции - изменений нет
    original, _ := repo.GetByID(ctx, user.ID)
    require.Equal(t, "John", original.Name)
}
```

---

## Параллельные интеграционные тесты

```go
func TestParallelIntegration(t *testing.T) {
    // Общий контейнер для всех тестов
    container := setupPostgresContainer(t)
    
    tests := []struct {
        name string
        fn   func(t *testing.T, db *sql.DB)
    }{
        {"CreateUser", testCreateUser},
        {"UpdateUser", testUpdateUser},
        {"DeleteUser", testDeleteUser},
    }
    
    for _, tt := range tests {
        tt := tt
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            
            // Каждый тест получает свою схему
            schema := fmt.Sprintf("test_%s_%d", tt.name, time.Now().UnixNano())
            db := createSchemaAndConnect(t, container, schema)
            defer db.Close()
            
            runMigrations(t, db)
            tt.fn(t, db)
        })
    }
}

func createSchemaAndConnect(t *testing.T, container *postgres.PostgresContainer, schema string) *sql.DB {
    t.Helper()
    
    ctx := context.Background()
    connStr, _ := container.ConnectionString(ctx, "sslmode=disable")
    
    db, _ := sql.Open("postgres", connStr)
    
    // Создаём отдельную схему
    _, err := db.Exec(fmt.Sprintf("CREATE SCHEMA %s", schema))
    require.NoError(t, err)
    
    _, err = db.Exec(fmt.Sprintf("SET search_path TO %s", schema))
    require.NoError(t, err)
    
    t.Cleanup(func() {
        db.Exec(fmt.Sprintf("DROP SCHEMA %s CASCADE", schema))
    })
    
    return db
}
```

---

## CI/CD интеграция

### GitHub Actions

```yaml
name: Integration Tests

on: [push, pull_request]

jobs:
  integration-tests:
    runs-on: ubuntu-latest
    
    services:
      postgres:
        image: postgres:16-alpine
        env:
          POSTGRES_USER: test
          POSTGRES_PASSWORD: test
          POSTGRES_DB: testdb
        ports:
          - 5432:5432
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    steps:
      - uses: actions/checkout@v4
      
      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      
      - name: Run integration tests
        env:
          DATABASE_URL: postgres://test:test@localhost:5432/testdb?sslmode=disable
        run: go test -tags=integration -v ./integration/...
```

### С testcontainers (без services)

```yaml
jobs:
  integration-tests:
    runs-on: ubuntu-latest
    
    steps:
      - uses: actions/checkout@v4
      
      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      
      # testcontainers сам запустит Docker контейнеры
      - name: Run integration tests
        run: go test -tags=integration -v ./integration/...
```

---

## Частые проблемы и решения

### 1. Медленные тесты

```go
// Переиспользуем контейнер между тестами
var (
    pgContainer *postgres.PostgresContainer
    pgOnce      sync.Once
)

func getPostgresContainer(t *testing.T) *postgres.PostgresContainer {
    pgOnce.Do(func() {
        ctx := context.Background()
        container, err := postgres.Run(ctx, "postgres:16-alpine")
        if err != nil {
            t.Fatal(err)
        }
        pgContainer = container
    })
    return pgContainer
}
```

### 2. Flaky тесты из-за timing

```go
// ПЛОХО - race condition
func TestAsync(t *testing.T) {
    go processAsync()
    time.Sleep(100 * time.Millisecond) // Ненадёжно!
    // проверки
}

// ХОРОШО - явное ожидание
func TestAsync(t *testing.T) {
    done := make(chan struct{})
    go func() {
        processAsync()
        close(done)
    }()
    
    select {
    case <-done:
        // проверки
    case <-time.After(5 * time.Second):
        t.Fatal("timeout")
    }
}

// Или с eventually
func TestAsyncWithRetry(t *testing.T) {
    go processAsync()
    
    require.Eventually(t, func() bool {
        return checkCondition()
    }, 5*time.Second, 100*time.Millisecond)
}
```

### 3. Утечка ресурсов

```go
func TestWithCleanup(t *testing.T) {
    container, err := postgres.Run(ctx, "postgres:16-alpine")
    require.NoError(t, err)
    
    // ВАЖНО: всегда cleanup
    t.Cleanup(func() {
        container.Terminate(context.Background())
    })
    
    // тест может паниковать - cleanup всё равно выполнится
}
```

---

## Вопросы на собеседовании

1. **Чем интеграционные тесты отличаются от unit?**
   - Unit тестируют изолированный код с моками
   - Integration тестируют взаимодействие реальных компонентов

2. **Как изолировать интеграционные тесты друг от друга?**
   - Отдельные схемы/базы для каждого теста
   - Truncate таблиц перед каждым тестом
   - Транзакции с rollback

3. **Как ускорить интеграционные тесты?**
   - Переиспользование контейнеров
   - Параллельное выполнение с изоляцией
   - Использование in-memory БД где возможно

4. **Когда использовать testcontainers vs docker-compose?**
   - testcontainers: программный контроль, изоляция тестов
   - docker-compose: сложные multi-service setups, локальная разработка

5. **Как тестировать внешние API?**
   - WireMock для stubbing
   - Записанные ответы (VCR pattern)
   - Sandbox/test environments провайдеров
