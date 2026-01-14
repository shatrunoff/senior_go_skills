# Unit Testing в Go

## Основы пакета testing

Go имеет встроенную поддержку тестирования. Файлы тестов заканчиваются на `_test.go`.

```go
// calculator.go
package calculator

func Add(a, b int) int {
    return a + b
}

func Divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

```go
// calculator_test.go
package calculator

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    if result != 5 {
        t.Errorf("Add(2, 3) = %d; want 5", result)
    }
}
```

---

## Table-Driven Tests (ВАЖНО!)

Идиоматический подход в Go. Позволяет легко добавлять новые кейсы.

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive numbers", 2, 3, 5},
        {"negative numbers", -1, -2, -3},
        {"zero", 0, 0, 0},
        {"mixed", -1, 5, 4},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", 
                    tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### Преимущества table-driven tests:
- Легко добавлять новые тест-кейсы
- Меньше дублирования кода
- Каждый кейс имеет имя (видно в выводе)
- Параллельное выполнение с `t.Parallel()`

---

## Параллельные тесты

```go
func TestAddParallel(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"case1", 1, 2, 3},
        {"case2", 10, 20, 30},
    }

    for _, tt := range tests {
        tt := tt // ВАЖНО: захват переменной для горутины
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel() // Запуск параллельно
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("got %d, want %d", result, tt.expected)
            }
        })
    }
}
```

### Нюанс с захватом переменной

```go
// НЕПРАВИЛЬНО - все горутины используют последнее значение tt
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        t.Parallel()
        // tt здесь будет последним элементом!
    })
}

// ПРАВИЛЬНО - Go 1.22+ автоматически фиксит это
// Для более ранних версий:
for _, tt := range tests {
    tt := tt // создаём локальную копию
    t.Run(tt.name, func(t *testing.T) {
        t.Parallel()
        // tt здесь корректный
    })
}
```

---

## Testify - assertions и require

```go
import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestWithTestify(t *testing.T) {
    // assert - продолжает выполнение при ошибке
    assert.Equal(t, 5, Add(2, 3))
    assert.NotNil(t, someValue)
    assert.True(t, condition)
    assert.Contains(t, "hello world", "world")
    assert.Len(t, slice, 3)
    
    // require - останавливает тест при ошибке
    require.NoError(t, err) // если err != nil, тест прекращается
    
    // Полезно для проверки предусловий
    result, err := Divide(10, 2)
    require.NoError(t, err)      // без этого result может быть невалидным
    assert.Equal(t, 5, result)
}
```

### Когда использовать assert vs require

```go
func TestUserCreation(t *testing.T) {
    user, err := CreateUser("john")
    
    // require - если err != nil, дальше проверять бессмысленно
    require.NoError(t, err)
    require.NotNil(t, user)
    
    // assert - можно проверить несколько полей
    assert.Equal(t, "john", user.Name)
    assert.NotEmpty(t, user.ID)
    assert.False(t, user.CreatedAt.IsZero())
}
```

---

## Mocking с gomock

### Установка

```bash
go install go.uber.org/mock/mockgen@latest
```

### Определение интерфейса

```go
// repository.go
package user

type UserRepository interface {
    GetByID(ctx context.Context, id string) (*User, error)
    Save(ctx context.Context, user *User) error
    Delete(ctx context.Context, id string) error
}

type User struct {
    ID    string
    Name  string
    Email string
}
```

### Генерация мока

```bash
mockgen -source=repository.go -destination=mock_repository.go -package=user
```

### Использование мока

```go
// service_test.go
package user

import (
    "context"
    "testing"
    "go.uber.org/mock/gomock"
    "github.com/stretchr/testify/assert"
)

func TestUserService_GetUser(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockRepo := NewMockUserRepository(ctrl)
    
    // Настройка ожиданий
    expectedUser := &User{ID: "123", Name: "John"}
    mockRepo.EXPECT().
        GetByID(gomock.Any(), "123").
        Return(expectedUser, nil).
        Times(1)

    service := NewUserService(mockRepo)
    user, err := service.GetUser(context.Background(), "123")

    assert.NoError(t, err)
    assert.Equal(t, expectedUser, user)
}
```

### Продвинутые матчеры gomock

```go
// Любой аргумент
mockRepo.EXPECT().GetByID(gomock.Any(), gomock.Any())

// Конкретное значение
mockRepo.EXPECT().GetByID(gomock.Any(), "123")

// Кастомный матчер
mockRepo.EXPECT().Save(gomock.Any(), gomock.Cond(func(x any) bool {
    user, ok := x.(*User)
    return ok && user.Name != ""
}))

// Порядок вызовов
gomock.InOrder(
    mockRepo.EXPECT().GetByID(gomock.Any(), "1"),
    mockRepo.EXPECT().Save(gomock.Any(), gomock.Any()),
)

// Количество вызовов
mockRepo.EXPECT().GetByID(gomock.Any(), "1").Times(2)
mockRepo.EXPECT().GetByID(gomock.Any(), "1").AnyTimes()
mockRepo.EXPECT().GetByID(gomock.Any(), "1").MinTimes(1)
mockRepo.EXPECT().GetByID(gomock.Any(), "1").MaxTimes(3)
```

---

## Testify Mocks (альтернатива gomock)

```go
// mock_repository.go
package user

import (
    "context"
    "github.com/stretchr/testify/mock"
)

type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*User, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*User), args.Error(1)
}

func (m *MockUserRepository) Save(ctx context.Context, user *User) error {
    args := m.Called(ctx, user)
    return args.Error(0)
}
```

```go
// service_test.go
func TestUserService_GetUser_Testify(t *testing.T) {
    mockRepo := new(MockUserRepository)
    
    expectedUser := &User{ID: "123", Name: "John"}
    mockRepo.On("GetByID", mock.Anything, "123").Return(expectedUser, nil)

    service := NewUserService(mockRepo)
    user, err := service.GetUser(context.Background(), "123")

    assert.NoError(t, err)
    assert.Equal(t, expectedUser, user)
    mockRepo.AssertExpectations(t)
}
```

---

## Test Fixtures и Helpers

### TestMain - setup/teardown для пакета

```go
func TestMain(m *testing.M) {
    // Setup перед всеми тестами
    setup()
    
    // Запуск тестов
    code := m.Run()
    
    // Teardown после всех тестов
    teardown()
    
    os.Exit(code)
}

func setup() {
    // Инициализация БД, загрузка конфигов и т.д.
}

func teardown() {
    // Очистка ресурсов
}
```

### t.Cleanup - cleanup для отдельного теста

```go
func TestWithCleanup(t *testing.T) {
    // Создаём временный файл
    f, err := os.CreateTemp("", "test")
    require.NoError(t, err)
    
    // Регистрируем cleanup - выполнится после теста
    t.Cleanup(func() {
        os.Remove(f.Name())
    })
    
    // Тест использует файл
    // ...
}
```

### Helper функции

```go
func TestSomething(t *testing.T) {
    user := createTestUser(t, "john")
    // ...
}

func createTestUser(t *testing.T, name string) *User {
    t.Helper() // Помечаем как helper - ошибки будут указывать на вызывающий код
    
    user, err := NewUser(name)
    if err != nil {
        t.Fatalf("failed to create test user: %v", err)
    }
    return user
}
```

---

## Тестирование HTTP handlers

```go
// handler.go
package api

import (
    "encoding/json"
    "net/http"
)

type UserHandler struct {
    repo UserRepository
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
    id := r.URL.Query().Get("id")
    if id == "" {
        http.Error(w, "id required", http.StatusBadRequest)
        return
    }
    
    user, err := h.repo.GetByID(r.Context(), id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}
```

```go
// handler_test.go
package api

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestGetUser(t *testing.T) {
    // Создаём мок репозитория
    mockRepo := new(MockUserRepository)
    mockRepo.On("GetByID", mock.Anything, "123").
        Return(&User{ID: "123", Name: "John"}, nil)
    
    handler := &UserHandler{repo: mockRepo}
    
    // Создаём тестовый запрос
    req := httptest.NewRequest(http.MethodGet, "/user?id=123", nil)
    rec := httptest.NewRecorder()
    
    // Вызываем handler
    handler.GetUser(rec, req)
    
    // Проверяем результат
    assert.Equal(t, http.StatusOK, rec.Code)
    assert.Contains(t, rec.Body.String(), "John")
}

func TestGetUser_MissingID(t *testing.T) {
    handler := &UserHandler{}
    
    req := httptest.NewRequest(http.MethodGet, "/user", nil)
    rec := httptest.NewRecorder()
    
    handler.GetUser(rec, req)
    
    assert.Equal(t, http.StatusBadRequest, rec.Code)
}
```

---

## Тестирование с context и timeout

```go
func TestWithTimeout(t *testing.T) {
    ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
    defer cancel()
    
    result, err := SlowOperation(ctx)
    
    if errors.Is(err, context.DeadlineExceeded) {
        t.Log("Operation timed out as expected")
        return
    }
    
    require.NoError(t, err)
    assert.NotEmpty(t, result)
}
```

---

## Golden Files (snapshot testing)

```go
import "github.com/sebdah/goldie/v2"

func TestJSONOutput(t *testing.T) {
    g := goldie.New(t)
    
    result := GenerateReport()
    
    // Сравнивает с файлом testdata/TestJSONOutput.golden
    // При первом запуске или с флагом -update создаёт файл
    g.AssertJson(t, "TestJSONOutput", result)
}
```

Запуск с обновлением golden files:
```bash
go test -update
```

---

## Fuzzing (Go 1.18+)

```go
func FuzzParseJSON(f *testing.F) {
    // Seed corpus - начальные данные
    f.Add([]byte(`{"name": "test"}`))
    f.Add([]byte(`{}`))
    f.Add([]byte(`{"count": 42}`))
    
    f.Fuzz(func(t *testing.T, data []byte) {
        var result map[string]any
        
        // Функция не должна паниковать
        err := json.Unmarshal(data, &result)
        if err != nil {
            return // Невалидный JSON - это ок
        }
        
        // Если распарсили, должны смочь сериализовать обратно
        _, err = json.Marshal(result)
        if err != nil {
            t.Errorf("failed to marshal: %v", err)
        }
    })
}
```

Запуск:
```bash
go test -fuzz=FuzzParseJSON -fuzztime=30s
```

---

## Покрытие кода (Coverage)

```bash
# Запуск с покрытием
go test -cover ./...

# Генерация отчёта
go test -coverprofile=coverage.out ./...

# HTML отчёт
go tool cover -html=coverage.out -o coverage.html

# Покрытие по функциям
go tool cover -func=coverage.out

# Покрытие с учётом всех пакетов (включая без тестов)
go test -coverpkg=./... -coverprofile=coverage.out ./...
```

### Coverage modes

```bash
# set - был ли statement выполнен (по умолчанию)
go test -covermode=set

# count - сколько раз выполнен
go test -covermode=count

# atomic - как count, но thread-safe (для -race)
go test -covermode=atomic
```

---

## Флаги go test

```bash
# Verbose output
go test -v

# Запуск конкретного теста
go test -run TestAdd

# Regex для имени теста
go test -run "TestAdd.*"

# Запуск подтеста
go test -run "TestAdd/positive"

# Короткий режим (пропуск долгих тестов)
go test -short

# Таймаут
go test -timeout 30s

# Параллелизм
go test -parallel 4

# Race detector
go test -race

# Без кэширования
go test -count=1

# Показать все тесты (включая пропущенные)
go test -v -json
```

---

## Пропуск тестов

```go
func TestLongRunning(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping in short mode")
    }
    // Долгий тест
}

func TestRequiresDocker(t *testing.T) {
    if os.Getenv("DOCKER_HOST") == "" {
        t.Skip("Docker not available")
    }
    // Тест с Docker
}

func TestOnlyOnLinux(t *testing.T) {
    if runtime.GOOS != "linux" {
        t.Skip("Linux only test")
    }
}
```

---

## Build Tags для тестов

```go
//go:build integration

package mypackage

func TestIntegration(t *testing.T) {
    // Этот тест запустится только с тегом
}
```

```bash
# Запуск с тегом
go test -tags=integration ./...
```

---

## Частые ошибки

### 1. Не используют t.Helper()

```go
// ПЛОХО - ошибка укажет на строку в helper
func assertEqual(t *testing.T, got, want int) {
    if got != want {
        t.Errorf("got %d, want %d", got, want)
    }
}

// ХОРОШО - ошибка укажет на вызывающий код
func assertEqual(t *testing.T, got, want int) {
    t.Helper()
    if got != want {
        t.Errorf("got %d, want %d", got, want)
    }
}
```

### 2. Забывают defer ctrl.Finish()

```go
func TestWithMock(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish() // ВАЖНО! Проверяет, что все ожидания выполнены
    
    // ...
}
```

### 3. Тестируют приватные детали

```go
// ПЛОХО - тестируем внутреннюю реализацию
func TestInternalCache(t *testing.T) {
    s := &Service{}
    s.cache["key"] = "value" // Доступ к приватному полю
}

// ХОРОШО - тестируем публичный API
func TestServiceCaching(t *testing.T) {
    s := NewService()
    s.Set("key", "value")
    got := s.Get("key")
    assert.Equal(t, "value", got)
}
```

### 4. Не изолируют тесты

```go
// ПЛОХО - тесты зависят друг от друга
var globalCounter int

func TestIncrement(t *testing.T) {
    globalCounter++
    assert.Equal(t, 1, globalCounter)
}

func TestIncrementAgain(t *testing.T) {
    globalCounter++
    assert.Equal(t, 2, globalCounter) // Зависит от порядка!
}

// ХОРОШО - каждый тест изолирован
func TestIncrement(t *testing.T) {
    counter := 0
    counter++
    assert.Equal(t, 1, counter)
}
```

---

## Вопросы на собеседовании

1. **Что такое table-driven tests и почему они популярны в Go?**
   - Структура с тест-кейсами + цикл с t.Run()
   - Легко добавлять кейсы, меньше дублирования, именованные подтесты

2. **Разница между assert и require в testify?**
   - assert продолжает выполнение, require останавливает тест
   - require для предусловий, assert для проверок

3. **Как работает t.Parallel()?**
   - Помечает тест для параллельного выполнения
   - Нужен захват переменных в цикле (до Go 1.22)

4. **Зачем нужен t.Helper()?**
   - Помечает функцию как helper
   - Ошибки указывают на вызывающий код, а не на helper

5. **Как тестировать код с внешними зависимостями?**
   - Dependency Injection через интерфейсы
   - Моки (gomock, testify/mock)
   - Для интеграционных тестов - testcontainers

6. **Что такое fuzzing и когда его использовать?**
   - Автоматическая генерация входных данных
   - Поиск edge cases, проверка на panic
   - Парсеры, валидаторы, криптография
