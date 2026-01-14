# fmt — Форматированный ввод/вывод

## Основные функции

```go
// Вывод
fmt.Print(a...)              // без newline
fmt.Println(a...)            // с newline
fmt.Printf(format, a...)     // форматированный

// В строку
fmt.Sprint(a...)             // -> string
fmt.Sprintf(format, a...)    // -> string

// В io.Writer
fmt.Fprint(w, a...)
fmt.Fprintf(w, format, a...)

// Ввод
fmt.Scan(&a, &b)             // из stdin
fmt.Scanf(format, &a)        // форматированный
fmt.Sscanf(str, format, &a)  // из строки
```

## Форматные глаголы

| Глагол | Описание |
|--------|----------|
| `%v` | значение в формате по умолчанию |
| `%+v` | структура с именами полей |
| `%#v` | Go-синтаксис значения |
| `%T` | тип значения |
| `%d` | целое число (десятичное) |
| `%b` | двоичное |
| `%x` | шестнадцатеричное (lowercase) |
| `%X` | шестнадцатеричное (uppercase) |
| `%f` | float (по умолчанию) |
| `%e` | научная нотация |
| `%s` | строка |
| `%q` | строка в кавычках |
| `%p` | указатель |
| `%t` | boolean |
| `%%` | литерал % |

## Флаги ширины и точности

```go
fmt.Printf("%10d", 42)      // "        42" (ширина 10)
fmt.Printf("%-10d", 42)     // "42        " (выравнивание влево)
fmt.Printf("%010d", 42)     // "0000000042" (заполнение нулями)
fmt.Printf("%.2f", 3.14159) // "3.14" (точность 2)
fmt.Printf("%8.2f", 3.14)   // "    3.14" (ширина 8, точность 2)
```

## Интерфейсы fmt

```go
// Stringer — кастомный %v и %s
type Stringer interface {
    String() string
}

// GoStringer — кастомный %#v
type GoStringer interface {
    GoString() string
}

// Formatter — полный контроль форматирования
type Formatter interface {
    Format(f State, verb rune)
}
```

## Частые ошибки

```go
// ❌ Неправильный тип
fmt.Printf("%d", "hello")  // %!d(string=hello)

// ❌ Лишние/недостающие аргументы
fmt.Printf("%d %d", 1)     // %!d(MISSING)

// ✅ Используй %v когда не уверен
fmt.Printf("%v", anything)
```

## Senior Tips

1. `%+v` для отладки структур
2. `%#v` для генерации Go-кода
3. `fmt.Errorf` с `%w` для wrapping ошибок
4. `fmt.Stringer` для кастомного вывода типов
