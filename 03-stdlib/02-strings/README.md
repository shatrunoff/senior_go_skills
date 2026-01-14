# strings — Работа со строками

## Поиск

```go
strings.Contains(s, substr)      // содержит подстроку?
strings.ContainsAny(s, chars)    // содержит любой символ из chars?
strings.HasPrefix(s, prefix)     // начинается с?
strings.HasSuffix(s, suffix)     // заканчивается на?
strings.Index(s, substr)         // индекс первого вхождения (-1 если нет)
strings.LastIndex(s, substr)     // индекс последнего вхождения
strings.Count(s, substr)         // количество вхождений
```

## Преобразование

```go
strings.ToUpper(s)               // UPPERCASE
strings.ToLower(s)               // lowercase
strings.Title(s)                 // Title Case (deprecated, use cases.Title)
strings.TrimSpace(s)             // убрать пробелы по краям
strings.Trim(s, cutset)          // убрать символы из cutset по краям
strings.TrimPrefix(s, prefix)    // убрать префикс
strings.TrimSuffix(s, suffix)    // убрать суффикс
strings.Replace(s, old, new, n)  // заменить n вхождений (-1 = все)
strings.ReplaceAll(s, old, new)  // заменить все
```

## Разделение и объединение

```go
strings.Split(s, sep)            // []string по разделителю
strings.SplitN(s, sep, n)        // максимум n частей
strings.Fields(s)                // по пробелам
strings.Join(slice, sep)         // объединить с разделителем
```

## strings.Builder — эффективная конкатенация

```go
var b strings.Builder
b.WriteString("Hello")
b.WriteByte(' ')
b.WriteString("World")
s := b.String() // "Hello World"
```

## strings.Reader — io.Reader из строки

```go
r := strings.NewReader("hello")
// Реализует: io.Reader, io.Seeker, io.ReaderAt, io.WriterTo
```

## Сравнение

```go
strings.EqualFold(a, b)          // регистронезависимое сравнение
strings.Compare(a, b)            // -1, 0, 1 (лучше использовать a < b)
```

## Senior Tips

1. `strings.Builder` вместо `+=` для конкатенации в цикле
2. `strings.Cut(s, sep)` (Go 1.18+) — удобнее чем Split для парсинга
3. Строки immutable — каждая операция создаёт новую строку
4. Для частых поисков используй `strings.Replacer`

```go
// strings.Cut — разделить на две части
before, after, found := strings.Cut("a=b", "=")
// before="a", after="b", found=true

// strings.Replacer — множественная замена
r := strings.NewReplacer("<", "&lt;", ">", "&gt;")
r.Replace("<html>") // "&lt;html&gt;"
```
