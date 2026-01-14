# E2E Testing в Go

## Что такое E2E тесты?

End-to-End тесты проверяют систему целиком, как её видит пользователь.

```
┌─────────────────────────────────────────────────────────────┐
│                      E2E Test                                │
│  ┌──────────┐    ┌─────────┐    ┌────────┐    ┌──────────┐  │
│  │  Client  │───▶│   API   │───▶│ Service│───▶│    DB    │  │
│  │ (HTTP)   │    │ Gateway │    │        │    │          │  │
│  └──────────┘    └─────────┘    └────────┘    └──────────┘  │
│       │                                             │        │
│       └─────────────────────────────────────────────┘        │
│                  Full system under test                      │
└─────────────────────────────────────────────────────────────┘
```

### Характеристики E2E тестов

| Аспект | Описание |
|--------|----------|
| Scope | Вся система от входа до выхода |
| Скорость | Медленные (секунды-минуты) |
| Стоимость | Дорогие в поддержке |
| Flakiness | Высокая вероятность нестабильности |
| Количество | 5-10% от всех тестов |
| Когда писать | Критические user flows |

---

## Структура E2E тестов

```
project/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   └── ...
├── e2e/
│   ├── setup_test.go      # Инициализация окружения
│   ├── api_test.go        # API тесты
│   ├── auth_test.go       # Аутентификация
│   ├── user_flow_test.go  # User scenarios
│   └── testdata/
│       └── fixtures.sql
└── docker-compose.e2e.yml
```

---

## Setup для E2E тестов

### docker-compose.e2e.yml

```yaml
version: '3.8'

services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://test:test@db:5432/testdb?sslmode=disable
      - REDIS_URL=redis://redis:6379
    depends_on:
      db:
        condition: service_healthy
      redis:
        condition: service_started

  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: test
      POSTGRES_PASSWORD: test
      POSTGRES_DB: testdb
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U test -d testdb"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
```

### Setup в Go

```go
//go:build e2e

package e2e

import (
    "context"
    "fmt"
    "net/http"
    "os"
    "testing"
    "time"
)

var (
    baseURL    string
    httpClient *http.Client
)

func TestMain(m *testing.M) {
    // Получаем URL из env или используем default
    baseURL = os.Getenv("API_URL")
    if baseURL == "" {
        baseURL = "http://localhost:8080"
    }

    httpClient = &http.Client{
        Timeout: 30 * time.Second,
    }

    // Ждём готовности сервиса
    if err := waitForService(baseURL + "/health"); err != nil {
        fmt.Printf("Service not ready: %v\n", err)
        os.Exit(1)
    }

    code := m.Run()
    os.Exit(code)
}

func waitForService(url string) error {
    ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
    defer cancel()

    ticker := time.NewTicker(time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return fmt.Errorf("timeout waiting for service")
        case <-ticker.C:
            resp, err := http.Get(url)
            if err == nil && resp.StatusCode == http.StatusOK {
                resp.Body.Close()
                return nil
            }
            if resp != nil {
                resp.Body.Close()
            }
        }
    }
}
```

---

## API E2E тесты

```go
//go:build e2e

package e2e

import (
    "bytes"
    "encoding/json"
    "net/http"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestUserRegistrationFlow(t *testing.T) {
    // 1. Регистрация
    registerBody := map[string]string{
        "email":    "newuser@example.com",
        "password": "securepass123",
        "name":     "New User",
    }
    
    resp := doRequest(t, "POST", "/api/v1/register", registerBody, nil)
    require.Equal(t, http.StatusCreated, resp.StatusCode)
    
    var registerResp struct {
        UserID string `json:"user_id"`
    }
    decodeJSON(t, resp, &registerResp)
    require.NotEmpty(t, registerResp.UserID)

    // 2. Логин
    loginBody := map[string]string{
        "email":    "newuser@example.com",
        "password": "securepass123",
    }
    
    resp = doRequest(t, "POST", "/api/v1/login", loginBody, nil)
    require.Equal(t, http.StatusOK, resp.StatusCode)
    
    var loginResp struct {
        Token string `json:"token"`
    }
    decodeJSON(t, resp, &loginResp)
    require.NotEmpty(t, loginResp.Token)

    // 3. Получение профиля с токеном
    headers := map[string]string{
        "Authorization": "Bearer " + loginResp.Token,
    }
    
    resp = doRequest(t, "GET", "/api/v1/profile", nil, headers)
    require.Equal(t, http.StatusOK, resp.StatusCode)
    
    var profile struct {
        Email string `json:"email"`
        Name  string `json:"name"`
    }
    decodeJSON(t, resp, &profile)
    assert.Equal(t, "newuser@example.com", profile.Email)
    assert.Equal(t, "New User", profile.Name)

    // 4. Cleanup - удаление пользователя
    resp = doRequest(t, "DELETE", "/api/v1/profile", nil, headers)
    require.Equal(t, http.StatusNoContent, resp.StatusCode)
}

// Helper functions
func doRequest(t *testing.T, method, path string, body any, headers map[string]string) *http.Response {
    t.Helper()

    var reqBody *bytes.Buffer
    if body != nil {
        data, err := json.Marshal(body)
        require.NoError(t, err)
        reqBody = bytes.NewBuffer(data)
    } else {
        reqBody = bytes.NewBuffer(nil)
    }

    req, err := http.NewRequest(method, baseURL+path, reqBody)
    require.NoError(t, err)

    req.Header.Set("Content-Type", "application/json")
    for k, v := range headers {
        req.Header.Set(k, v)
    }

    resp, err := httpClient.Do(req)
    require.NoError(t, err)

    return resp
}

func decodeJSON(t *testing.T, resp *http.Response, v any) {
    t.Helper()
    defer resp.Body.Close()
    err := json.NewDecoder(resp.Body).Decode(v)
    require.NoError(t, err)
}
```

---

## Сценарные тесты (User Flows)

```go
func TestOrderFlow(t *testing.T) {
    // Setup: создаём пользователя и получаем токен
    token := createUserAndLogin(t)
    headers := authHeaders(token)

    t.Run("complete order flow", func(t *testing.T) {
        // 1. Добавляем товары в корзину
        addToCart(t, headers, "product-1", 2)
        addToCart(t, headers, "product-2", 1)

        // 2. Проверяем корзину
        cart := getCart(t, headers)
        assert.Len(t, cart.Items, 2)
        assert.Equal(t, 3, cart.TotalItems)

        // 3. Создаём заказ
        order := createOrder(t, headers, cart.ID)
        assert.Equal(t, "pending", order.Status)
        assert.NotEmpty(t, order.ID)

        // 4. Оплачиваем
        payment := processPayment(t, headers, order.ID, "card_token_xxx")
        assert.Equal(t, "success", payment.Status)

        // 5. Проверяем статус заказа
        updatedOrder := getOrder(t, headers, order.ID)
        assert.Equal(t, "paid", updatedOrder.Status)

        // 6. Корзина должна быть пустой
        cart = getCart(t, headers)
        assert.Empty(t, cart.Items)
    })
}

func addToCart(t *testing.T, headers map[string]string, productID string, qty int) {
    t.Helper()
    body := map[string]any{
        "product_id": productID,
        "quantity":   qty,
    }
    resp := doRequest(t, "POST", "/api/v1/cart/items", body, headers)
    require.Equal(t, http.StatusOK, resp.StatusCode)
    resp.Body.Close()
}

func getCart(t *testing.T, headers map[string]string) *Cart {
    t.Helper()
    resp := doRequest(t, "GET", "/api/v1/cart", nil, headers)
    require.Equal(t, http.StatusOK, resp.StatusCode)
    
    var cart Cart
    decodeJSON(t, resp, &cart)
    return &cart
}
```

---

## Тестирование с Playwright/Rod (Browser E2E)

Для веб-приложений с UI можно использовать headless browser.

```go
import "github.com/go-rod/rod"

func TestLoginPageE2E(t *testing.T) {
    browser := rod.New().MustConnect()
    defer browser.MustClose()

    page := browser.MustPage(baseURL + "/login")

    // Заполняем форму
    page.MustElement("#email").MustInput("user@example.com")
    page.MustElement("#password").MustInput("password123")
    page.MustElement("#submit").MustClick()

    // Ждём редиректа
    page.MustWaitNavigation()

    // Проверяем, что попали на dashboard
    assert.Contains(t, page.MustInfo().URL, "/dashboard")
    
    // Проверяем приветствие
    welcome := page.MustElement(".welcome-message").MustText()
    assert.Contains(t, welcome, "Welcome")
}
```

---

## gRPC E2E тесты

```go
func TestGRPCUserService(t *testing.T) {
    // Подключаемся к gRPC серверу
    conn, err := grpc.Dial(
        "localhost:9090",
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
    require.NoError(t, err)
    defer conn.Close()

    client := pb.NewUserServiceClient(conn)
    ctx := context.Background()

    // Создаём пользователя
    createResp, err := client.CreateUser(ctx, &pb.CreateUserRequest{
        Email: "grpc-user@example.com",
        Name:  "gRPC User",
    })
    require.NoError(t, err)
    require.NotEmpty(t, createResp.UserId)

    // Получаем пользователя
    getResp, err := client.GetUser(ctx, &pb.GetUserRequest{
        UserId: createResp.UserId,
    })
    require.NoError(t, err)
    assert.Equal(t, "grpc-user@example.com", getResp.Email)

    // Удаляем
    _, err = client.DeleteUser(ctx, &pb.DeleteUserRequest{
        UserId: createResp.UserId,
    })
    require.NoError(t, err)
}
```

---

## Работа с тестовыми данными

### Seed данные перед тестами

```go
func seedTestData(t *testing.T) {
    t.Helper()
    
    // Используем admin API или прямой доступ к БД
    resp := doRequest(t, "POST", "/api/admin/seed", map[string]any{
        "users":    10,
        "products": 50,
        "orders":   20,
    }, adminHeaders())
    
    require.Equal(t, http.StatusOK, resp.StatusCode)
    resp.Body.Close()
}

func cleanupTestData(t *testing.T) {
    t.Helper()
    
    resp := doRequest(t, "POST", "/api/admin/cleanup", nil, adminHeaders())
    require.Equal(t, http.StatusOK, resp.StatusCode)
    resp.Body.Close()
}

func TestWithSeededData(t *testing.T) {
    seedTestData(t)
    t.Cleanup(func() {
        cleanupTestData(t)
    })
    
    // Тесты с предзаполненными данными
}
```

### Изоляция через уникальные данные

```go
func uniqueEmail() string {
    return fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
}

func TestUserCreation(t *testing.T) {
    email := uniqueEmail() // Уникальный email для каждого запуска
    
    // Создаём пользователя
    resp := doRequest(t, "POST", "/api/v1/users", map[string]string{
        "email": email,
        "name":  "Test User",
    }, nil)
    
    require.Equal(t, http.StatusCreated, resp.StatusCode)
}
```

---

## Retry и устойчивость к flaky тестам

```go
import "github.com/avast/retry-go"

func TestWithRetry(t *testing.T) {
    err := retry.Do(
        func() error {
            resp := doRequest(t, "GET", "/api/v1/status", nil, nil)
            defer resp.Body.Close()
            
            if resp.StatusCode != http.StatusOK {
                return fmt.Errorf("unexpected status: %d", resp.StatusCode)
            }
            return nil
        },
        retry.Attempts(3),
        retry.Delay(time.Second),
        retry.DelayType(retry.BackOffDelay),
    )
    require.NoError(t, err)
}

// Eventually для асинхронных операций
func TestAsyncOperation(t *testing.T) {
    // Запускаем async операцию
    resp := doRequest(t, "POST", "/api/v1/jobs", map[string]string{
        "type": "export",
    }, authHeaders(token))
    require.Equal(t, http.StatusAccepted, resp.StatusCode)
    
    var job struct {
        ID string `json:"id"`
    }
    decodeJSON(t, resp, &job)

    // Ждём завершения
    require.Eventually(t, func() bool {
        resp := doRequest(t, "GET", "/api/v1/jobs/"+job.ID, nil, authHeaders(token))
        defer resp.Body.Close()
        
        var status struct {
            Status string `json:"status"`
        }
        json.NewDecoder(resp.Body).Decode(&status)
        
        return status.Status == "completed"
    }, 30*time.Second, time.Second, "job did not complete in time")
}
```

---

## CI/CD для E2E тестов

### GitHub Actions

```yaml
name: E2E Tests

on:
  push:
    branches: [main]
  pull_request:

jobs:
  e2e:
    runs-on: ubuntu-latest
    
    steps:
      - uses: actions/checkout@v4
      
      - name: Start services
        run: docker-compose -f docker-compose.e2e.yml up -d
      
      - name: Wait for services
        run: |
          timeout 60 bash -c 'until curl -s http://localhost:8080/health; do sleep 1; done'
      
      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      
      - name: Run E2E tests
        env:
          API_URL: http://localhost:8080
        run: go test -tags=e2e -v -timeout=10m ./e2e/...
      
      - name: Collect logs on failure
        if: failure()
        run: docker-compose -f docker-compose.e2e.yml logs
      
      - name: Cleanup
        if: always()
        run: docker-compose -f docker-compose.e2e.yml down -v
```

---

## Best Practices

### 1. Независимость тестов

```go
// ПЛОХО - тесты зависят друг от друга
func TestCreateUser(t *testing.T) {
    // создаёт user с ID 1
}

func TestGetUser(t *testing.T) {
    // ожидает user с ID 1 - зависит от предыдущего теста!
}

// ХОРОШО - каждый тест самодостаточен
func TestGetUser(t *testing.T) {
    // Arrange - создаём свои данные
    userID := createTestUser(t)
    
    // Act
    user := getUser(t, userID)
    
    // Assert
    assert.NotNil(t, user)
    
    // Cleanup
    deleteUser(t, userID)
}
```

### 2. Явные ожидания вместо sleep

```go
// ПЛОХО
time.Sleep(5 * time.Second)

// ХОРОШО
require.Eventually(t, condition, timeout, interval)
```

### 3. Понятные сообщения об ошибках

```go
// ПЛОХО
assert.Equal(t, expected, actual)

// ХОРОШО
assert.Equal(t, expected, actual, 
    "user profile should contain updated email after PATCH request")
```

### 4. Логирование для отладки

```go
func TestComplexFlow(t *testing.T) {
    t.Log("Step 1: Creating user")
    user := createUser(t)
    t.Logf("Created user: %+v", user)
    
    t.Log("Step 2: Creating order")
    order := createOrder(t, user.ID)
    t.Logf("Created order: %+v", order)
    
    // При падении теста увидим все шаги
}
```

---

## Вопросы на собеседовании

1. **Когда писать E2E тесты, а когда достаточно unit/integration?**
   - E2E для критических user flows (регистрация, оплата)
   - Unit/integration для бизнес-логики и edge cases
   - E2E дорогие - покрывать только важное

2. **Как бороться с flaky E2E тестами?**
   - Явные ожидания вместо sleep
   - Retry механизмы
   - Изоляция данных
   - Стабильное тестовое окружение

3. **Как организовать тестовые данные для E2E?**
   - Seed перед тестами
   - Уникальные данные для каждого теста
   - Cleanup после тестов
   - Factory pattern

4. **Как ускорить E2E тесты?**
   - Параллельное выполнение независимых тестов
   - Переиспользование сессий/токенов
   - Минимизация количества E2E в пользу integration
   - Запуск только на main branch

5. **Что тестировать E2E, а что нет?**
   - ДА: критические flows, интеграция компонентов
   - НЕТ: edge cases, валидация, unit логика
