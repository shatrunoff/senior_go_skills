# bytes — Работа с байтами

## Поиск (аналогично strings)

```go
bytes.Contains(b, subslice)
bytes.ContainsAny(b, chars)
bytes.HasPrefix(b, prefix)
bytes.HasSuffix(b, suffix)
bytes.Index(b, sep)
bytes.LastIndex(b, sep)
bytes.Count(b, sep)
```

## Преобразование

```go
bytes.ToUpper(b)
bytes.ToLower(b)
bytes.TrimSpace(b)
bytes.Trim(b, cutset)
bytes.TrimPrefix(b, prefix)
bytes.TrimSuffix(b, suffix)
bytes.Replace(b, old, new, n)
bytes.ReplaceAll(b, old, new)
```

## Разделение и объединение

```go
bytes.Split(b, sep)
bytes.SplitN(b, sep, n)
bytes.Fields(b)              // по пробелам
bytes.Join(slices, sep)
```

## Сравнение

```go
bytes.Equal(a, b)            // a == b
bytes.EqualFold(a, b)        // регистронезависимо
bytes.Compare(a, b)          // -1, 0, 1
```

## bytes.Buffer — динамический буфер

```go
var buf bytes.Buffer

// Запись
buf.Write([]byte("hello"))
buf.WriteString(" world")
buf.WriteByte('!')
buf.WriteRune('世')

// Чтение
buf.Read(p)                  // в slice
buf.ReadByte()
buf.ReadString('\n')
buf.ReadBytes('\n')

// Получение данных
buf.Bytes()                  // []byte (ссылка на внутренний буфер!)
buf.String()                 // string (копия)

// Управление
buf.Len()                    // длина данных
buf.Cap()                    // ёмкость
buf.Reset()                  // очистить
buf.Truncate(n)              // обрезать до n байт
buf.Grow(n)                  // зарезервировать n байт
```

## bytes.Reader — io.Reader из []byte

```go
r := bytes.NewReader(data)

// Реализует:
// io.Reader, io.ReaderAt, io.Seeker
// io.WriterTo, io.ByteScanner, io.RuneScanner

r.Len()                      // оставшиеся байты
r.Size()                     // исходный размер
r.Reset(newData)             // переиспользовать
```

## Создание буфера

```go
// Пустой
var buf bytes.Buffer

// Из строки
buf := bytes.NewBufferString("hello")

// Из slice
buf := bytes.NewBuffer(data)

// С предаллокацией
buf := bytes.NewBuffer(make([]byte, 0, 1024))
```

## bytes.Cut (Go 1.18+)

```go
before, after, found := bytes.Cut([]byte("a=b"), []byte("="))
// before=[]byte("a"), after=[]byte("b"), found=true
```

## Senior Tips

1. `bytes.Buffer` реализует `io.Reader`, `io.Writer`, `io.ByteScanner`
2. `Bytes()` возвращает ссылку — не модифицируй после записи в буфер
3. Для конкатенации в цикле `bytes.Buffer` эффективнее `append`
4. `bytes.Reader` — zero-copy чтение из []byte
5. Используй `Grow()` если знаешь примерный размер

```go
// Эффективная конкатенация
var buf bytes.Buffer
buf.Grow(estimatedSize)
for _, s := range strings {
    buf.WriteString(s)
}
result := buf.Bytes()

// bytes.Buffer как io.Writer
json.NewEncoder(&buf).Encode(data)
```

## bytes vs strings

| bytes | strings |
|-------|---------|
| `[]byte` | `string` |
| Mutable | Immutable |
| `bytes.Buffer` | `strings.Builder` |
| `bytes.Reader` | `strings.Reader` |

Функции идентичны, выбирай по типу данных.
