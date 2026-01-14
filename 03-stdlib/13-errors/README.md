# errors — Обработка ошибок

## Создание ошибок

```go
// Простая ошибка
err := errors.New("something went wrong")

// Форматированная ошибка
err := fmt.Errorf("user %d not found", userID)
```

## Wrapping ошибок (Go 1.13+)

```go
// Обернуть ошибку
err := fmt.Errorf("failed to process: %w", originalErr)

// Получить оригинальную ошибку
unwrapped := errors.Unwrap(err)
```

## errors.Is — проверка типа ошибки

```go
if errors.Is(err, os.ErrNotExist) {
    // файл не найден
}

if errors.Is(err, context.DeadlineExceeded) {
    // таймаут
}

// Работает через цепочку Unwrap
err := fmt.Errorf("wrap: %w", os.ErrNotExist)
errors.Is(err, os.ErrNotExist)  // true
```

## errors.As — извлечение типизированной ошибки

```go
var pathErr *os.PathError
if errors.As(err, &pathErr) {
    fmt.Println(pathErr.Path)
    fmt.Println(pathErr.Op)
}

var netErr net.Error
if errors.As(err, &netErr) {
    if netErr.Timeout() {
        // таймаут сети
    }
}
```

## Sentinel errors

```go
// Определение
var ErrNotFound = errors.New("not found")
var ErrInvalidInput = errors.New("invalid input")

// Использование
func GetUser(id int) (*User, error) {
    if id <= 0 {
        return nil, ErrInvalidInput
    }
    // ...
    return nil, ErrNotFound
}

// Проверка
if errors.Is(err, ErrNotFound) {
    // обработка
}
```

## Кастомные типы ошибок

```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Использование
err := &ValidationError{Field: "email", Message: "invalid format"}

// Проверка
var valErr *ValidationError
if errors.As(err, &valErr) {
    fmt.Println(valErr.Field)
}
```

## errors.Join (Go 1.20+)

```go
// Объединить несколько ошибок
err := errors.Join(err1, err2, err3)

// errors.Is работает для всех
errors.Is(err, err1)  // true
errors.Is(err, err2)  // true
```

## Паттерны обработки ошибок

```go
// 1. Проброс с контекстом
func ProcessFile(path string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("process file %s: %w", path, err)
    }
    // ...
}

// 2. Обработка конкретных ошибок
func GetConfig() (*Config, error) {
    data, err := os.ReadFile("config.json")
    if errors.Is(err, os.ErrNotExist) {
        return DefaultConfig(), nil  // fallback
    }
    if err != nil {
        return nil, err
    }
    // ...
}

// 3. Retry при временных ошибках
func fetchWithRetry(url string) error {
    var lastErr error
    for i := 0; i < 3; i++ {
        err := fetch(url)
        if err == nil {
            return nil
        }
        var netErr net.Error
        if errors.As(err, &netErr) && netErr.Temporary() {
            lastErr = err
            time.Sleep(time.Second << i)
            continue
        }
        return err  // не временная ошибка
    }
    return lastErr
}
```

## Senior Tips

1. Всегда используй `%w` для wrapping, не `%v`
2. `errors.Is` для sentinel errors, `errors.As` для типов
3. Добавляй контекст при проброске: `fmt.Errorf("operation: %w", err)`
4. Не логируй и не возвращай — выбери одно
5. Sentinel errors экспортируй, типы ошибок — по необходимости

```go
// ❌ Плохо — теряется цепочка
return fmt.Errorf("failed: %v", err)

// ✅ Хорошо — сохраняется цепочка
return fmt.Errorf("failed: %w", err)

// ❌ Плохо — дублирование
if err != nil {
    log.Println(err)
    return err
}

// ✅ Хорошо — обработка на верхнем уровне
if err != nil {
    return fmt.Errorf("process: %w", err)
}
```
