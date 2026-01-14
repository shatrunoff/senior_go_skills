# strconv — Конвертация строк

## Строка → Число

```go
// Целые числа
i, err := strconv.Atoi("42")           // string -> int
i64, err := strconv.ParseInt("42", 10, 64)  // base 10, 64-bit
u64, err := strconv.ParseUint("42", 10, 64)

// Float
f, err := strconv.ParseFloat("3.14", 64)  // 64-bit float

// Bool
b, err := strconv.ParseBool("true")  // "1", "t", "T", "true", "TRUE", "True"
```

## Число → Строка

```go
// Целые числа
s := strconv.Itoa(42)                    // int -> string
s := strconv.FormatInt(42, 10)           // int64 -> string (base 10)
s := strconv.FormatInt(42, 2)            // "101010" (binary)
s := strconv.FormatInt(42, 16)           // "2a" (hex)

// Float
s := strconv.FormatFloat(3.14159, 'f', 2, 64)  // "3.14"
// fmt: 'f' (decimal), 'e' (exponent), 'g' (auto)
// prec: точность (-1 = минимально необходимая)

// Bool
s := strconv.FormatBool(true)  // "true"
```

## Append-версии (zero allocation)

```go
buf := make([]byte, 0, 32)
buf = strconv.AppendInt(buf, 42, 10)
buf = strconv.AppendFloat(buf, 3.14, 'f', 2, 64)
buf = strconv.AppendBool(buf, true)
```

## Кавычки и экранирование

```go
// Добавить кавычки
strconv.Quote("hello\nworld")     // "\"hello\\nworld\""
strconv.QuoteRune('世')           // "'世'"

// Убрать кавычки
s, err := strconv.Unquote(`"hello"`)  // "hello"
```

## Обработка ошибок

```go
i, err := strconv.Atoi("not a number")
if err != nil {
    // *strconv.NumError
    var numErr *strconv.NumError
    if errors.As(err, &numErr) {
        fmt.Println(numErr.Func)  // "Atoi"
        fmt.Println(numErr.Num)   // "not a number"
        fmt.Println(numErr.Err)   // strconv.ErrSyntax
    }
}

// Типы ошибок
strconv.ErrSyntax  // неверный синтаксис
strconv.ErrRange   // значение вне диапазона
```

## Senior Tips

1. `Atoi`/`Itoa` — только для int, для int64 используй `ParseInt`/`FormatInt`
2. Append-версии для hot path (избегают аллокаций)
3. Всегда проверяй ошибки при парсинге пользовательского ввода
4. `ParseInt` с base=0 автоопределяет систему счисления (0x, 0o, 0b)

```go
// Автоопределение базы
strconv.ParseInt("0x2a", 0, 64)  // 42 (hex)
strconv.ParseInt("0o52", 0, 64)  // 42 (octal)
strconv.ParseInt("0b101010", 0, 64)  // 42 (binary)
```
