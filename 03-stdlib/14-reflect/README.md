# reflect — Рефлексия

## Когда использовать

- Сериализация/десериализация (JSON, ORM)
- Dependency injection
- Валидация struct tags
- Generic код до Go 1.18

⚠️ Рефлексия медленная и небезопасная — избегай если возможно.

## reflect.Type и reflect.Value

```go
t := reflect.TypeOf(x)   // тип
v := reflect.ValueOf(x)  // значение

t.Kind()    // reflect.Int, reflect.Struct, reflect.Ptr, ...
t.Name()    // имя типа
t.String()  // полное имя с пакетом

v.Kind()
v.Type()
v.Interface()  // обратно в interface{}
```

## Работа со структурами

```go
type User struct {
    Name string `json:"name" validate:"required"`
    Age  int    `json:"age"`
}

u := User{Name: "Alice", Age: 30}
t := reflect.TypeOf(u)
v := reflect.ValueOf(u)

// Количество полей
t.NumField()

// Итерация по полям
for i := 0; i < t.NumField(); i++ {
    field := t.Field(i)        // reflect.StructField
    value := v.Field(i)        // reflect.Value
    
    field.Name                 // "Name"
    field.Type                 // reflect.Type
    field.Tag.Get("json")      // "name"
    field.Tag.Get("validate")  // "required"
    
    value.Interface()          // значение поля
}

// По имени
field, ok := t.FieldByName("Name")
value := v.FieldByName("Name")
```

## Изменение значений

```go
// Нужен указатель!
u := &User{Name: "Alice"}
v := reflect.ValueOf(u).Elem()  // Elem() разыменовывает указатель

if v.CanSet() {
    nameField := v.FieldByName("Name")
    if nameField.CanSet() {
        nameField.SetString("Bob")
    }
}
```

## Работа с указателями

```go
v := reflect.ValueOf(ptr)

v.Kind() == reflect.Ptr  // это указатель?
v.IsNil()                // nil?
v.Elem()                 // разыменовать

// Создать указатель
ptrType := reflect.PtrTo(t)
ptr := reflect.New(t)    // *T
```

## Работа со slice и map

```go
// Slice
s := []int{1, 2, 3}
v := reflect.ValueOf(s)
v.Len()
v.Index(0).Int()

// Map
m := map[string]int{"a": 1}
v := reflect.ValueOf(m)
v.MapKeys()                    // []reflect.Value ключей
v.MapIndex(reflect.ValueOf("a"))  // значение по ключу

// Итерация по map
iter := v.MapRange()
for iter.Next() {
    key := iter.Key()
    val := iter.Value()
}
```

## Вызов функций

```go
fn := reflect.ValueOf(myFunc)
args := []reflect.Value{
    reflect.ValueOf(arg1),
    reflect.ValueOf(arg2),
}
results := fn.Call(args)
```

## Создание значений

```go
// Новый экземпляр типа
t := reflect.TypeOf(User{})
v := reflect.New(t)        // *User
user := v.Interface().(*User)

// Slice
sliceType := reflect.SliceOf(reflect.TypeOf(0))
slice := reflect.MakeSlice(sliceType, 0, 10)

// Map
mapType := reflect.MapOf(reflect.TypeOf(""), reflect.TypeOf(0))
m := reflect.MakeMap(mapType)
```

## Проверка типов

```go
v.Kind() == reflect.Struct
v.Kind() == reflect.Ptr
v.Kind() == reflect.Slice
v.Kind() == reflect.Map
v.Kind() == reflect.Func
v.Kind() == reflect.Interface

// Реализует интерфейс?
errorType := reflect.TypeOf((*error)(nil)).Elem()
t.Implements(errorType)

// Конвертируется?
t.ConvertibleTo(targetType)
t.AssignableTo(targetType)
```

## Пример: простой валидатор

```go
func Validate(v interface{}) error {
    val := reflect.ValueOf(v)
    if val.Kind() == reflect.Ptr {
        val = val.Elem()
    }
    typ := val.Type()
    
    for i := 0; i < typ.NumField(); i++ {
        field := typ.Field(i)
        value := val.Field(i)
        
        if field.Tag.Get("validate") == "required" {
            if value.IsZero() {
                return fmt.Errorf("%s is required", field.Name)
            }
        }
    }
    return nil
}
```

## Senior Tips

1. Кэшируй `reflect.Type` — получение типа дорогое
2. `reflect.Value` нельзя сравнивать через `==`
3. Приватные поля нельзя изменять через рефлексию
4. Используй generics (Go 1.18+) вместо рефлексии где возможно
5. `reflect.DeepEqual` для сравнения сложных структур

```go
// Кэширование типов
var userType = reflect.TypeOf(User{})

// DeepEqual для тестов
reflect.DeepEqual(got, want)
```
