# encoding/json — JSON сериализация

## Базовое использование

```go
// Структура -> JSON
data, err := json.Marshal(v)
data, err := json.MarshalIndent(v, "", "  ")  // с отступами

// JSON -> Структура
err := json.Unmarshal(data, &v)
```

## Struct tags

```go
type User struct {
    ID        int    `json:"id"`                    // переименовать
    Name      string `json:"name,omitempty"`        // пропустить если пусто
    Password  string `json:"-"`                     // игнорировать
    Email     string `json:"email,omitempty"`
    CreatedAt time.Time `json:"created_at"`
}
```

## omitempty — что считается "пустым"

- `0` для чисел
- `false` для bool
- `""` для строк
- `nil` для указателей, slice, map, interface
- НЕ работает для struct (используй указатель)

```go
type Response struct {
    Data  *Data `json:"data,omitempty"`   // nil = пропустить
    Error *Error `json:"error,omitempty"`
}
```

## Streaming с Encoder/Decoder

```go
// Запись в io.Writer
enc := json.NewEncoder(w)
enc.SetIndent("", "  ")
enc.Encode(v)

// Чтение из io.Reader
dec := json.NewDecoder(r)
dec.Decode(&v)

// Чтение нескольких объектов
for dec.More() {
    var item Item
    dec.Decode(&item)
}
```

## Работа с динамическим JSON

```go
// В map
var data map[string]interface{}
json.Unmarshal(jsonBytes, &data)

// В json.RawMessage (отложенный парсинг)
type Response struct {
    Type string          `json:"type"`
    Data json.RawMessage `json:"data"`
}

// Парсинг позже
var user User
json.Unmarshal(resp.Data, &user)
```

## Кастомная сериализация

```go
type Status int

func (s Status) MarshalJSON() ([]byte, error) {
    return json.Marshal(s.String())
}

func (s *Status) UnmarshalJSON(data []byte) error {
    var str string
    if err := json.Unmarshal(data, &str); err != nil {
        return err
    }
    *s = ParseStatus(str)
    return nil
}
```

## json.Number — точные числа

```go
dec := json.NewDecoder(r)
dec.UseNumber()  // числа как json.Number, не float64

var data map[string]interface{}
dec.Decode(&data)

num := data["id"].(json.Number)
i, _ := num.Int64()
f, _ := num.Float64()
s := num.String()
```

## Валидация JSON

```go
if json.Valid(data) {
    // валидный JSON
}
```

## Обработка ошибок

```go
err := json.Unmarshal(data, &v)
if err != nil {
    var syntaxErr *json.SyntaxError
    var typeErr *json.UnmarshalTypeError
    
    switch {
    case errors.As(err, &syntaxErr):
        // ошибка синтаксиса на позиции syntaxErr.Offset
    case errors.As(err, &typeErr):
        // неверный тип для поля typeErr.Field
    }
}
```

## Senior Tips

1. `Decoder` эффективнее `Unmarshal` для io.Reader (нет промежуточного []byte)
2. `json.RawMessage` для частичного парсинга или сохранения без изменений
3. `UseNumber()` для точных чисел (ID, деньги)
4. Указатели в структурах для различения "не передано" и "передано null"
5. `DisallowUnknownFields()` для строгого парсинга

```go
// Строгий парсинг
dec := json.NewDecoder(r)
dec.DisallowUnknownFields()
if err := dec.Decode(&v); err != nil {
    // ошибка если есть неизвестные поля
}

// Различие null и отсутствия
type Update struct {
    Name *string `json:"name"`  // nil = не передано, *"" = передано ""
}
```
