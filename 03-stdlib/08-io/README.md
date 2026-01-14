# io — Интерфейсы ввода/вывода

## Основные интерфейсы

```go
// Читатель
type Reader interface {
    Read(p []byte) (n int, err error)
}

// Писатель
type Writer interface {
    Write(p []byte) (n int, err error)
}

// Закрыватель
type Closer interface {
    Close() error
}

// Комбинации
type ReadWriter interface { Reader; Writer }
type ReadCloser interface { Reader; Closer }
type WriteCloser interface { Writer; Closer }
type ReadWriteCloser interface { Reader; Writer; Closer }
```

## Полезные функции

```go
// Копирование
io.Copy(dst Writer, src Reader)           // копировать всё
io.CopyN(dst, src, n)                     // копировать n байт
io.CopyBuffer(dst, src, buf)              // с буфером

// Чтение
io.ReadAll(r Reader) ([]byte, error)      // прочитать всё
io.ReadFull(r, buf)                       // заполнить buf полностью
io.ReadAtLeast(r, buf, min)               // минимум min байт

// Запись
io.WriteString(w Writer, s string)        // записать строку

// Ограничение
io.LimitReader(r, n)                      // максимум n байт
```

## io.Pipe — синхронный pipe

```go
pr, pw := io.Pipe()

go func() {
    defer pw.Close()
    pw.Write([]byte("hello"))
}()

data, _ := io.ReadAll(pr)
```

## io.MultiReader / io.MultiWriter

```go
// Читать из нескольких источников последовательно
r := io.MultiReader(r1, r2, r3)

// Писать в несколько назначений одновременно
w := io.MultiWriter(w1, w2, w3)
```

## io.TeeReader — читать и копировать

```go
// Всё что читается из r, копируется в w
tr := io.TeeReader(r, w)
io.ReadAll(tr)  // данные идут и в результат, и в w
```

## io.SectionReader — чтение секции

```go
// Читать только часть ReaderAt
sr := io.NewSectionReader(r, offset, size)
```

## Дополнительные интерфейсы

```go
// Позиционирование
type Seeker interface {
    Seek(offset int64, whence int) (int64, error)
}
// whence: io.SeekStart, io.SeekCurrent, io.SeekEnd

// Чтение по смещению (без изменения позиции)
type ReaderAt interface {
    ReadAt(p []byte, off int64) (n int, err error)
}

// Запись по смещению
type WriterAt interface {
    WriteAt(p []byte, off int64) (n int, err error)
}

// Чтение байта
type ByteReader interface {
    ReadByte() (byte, error)
}

// Запись строки
type StringWriter interface {
    WriteString(s string) (n int, err error)
}
```

## io.EOF и обработка ошибок

```go
n, err := r.Read(buf)
if err != nil {
    if err == io.EOF {
        // нормальное завершение
    } else {
        // реальная ошибка
    }
}
// Важно: n может быть > 0 даже при err == io.EOF!
```

## Senior Tips

1. Всегда проверяй `n` даже при ошибке — данные могут быть частично прочитаны
2. `io.ReadAll` опасен для больших файлов — используй streaming
3. `io.Copy` использует `WriterTo`/`ReaderFrom` если доступны (zero-copy)
4. Закрывай ресурсы через `defer` сразу после открытия
5. `io.Discard` — /dev/null для Go

```go
// Отбросить данные
io.Copy(io.Discard, r)

// Подсчитать байты без сохранения
n, _ := io.Copy(io.Discard, r)
```
