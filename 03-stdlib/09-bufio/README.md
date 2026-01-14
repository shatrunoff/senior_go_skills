# bufio — Буферизованный I/O

## bufio.Reader

```go
r := bufio.NewReader(file)           // буфер 4096 байт
r := bufio.NewReaderSize(file, 8192) // кастомный размер

// Чтение
b, err := r.ReadByte()               // один байт
line, err := r.ReadString('\n')      // до разделителя (включая его)
line, isPrefix, err := r.ReadLine()  // без \n, isPrefix если строка длиннее буфера
slice, err := r.ReadSlice('\n')      // возвращает slice буфера (опасно!)
bytes, err := r.ReadBytes('\n')      // копия данных

// Peek без продвижения
data, err := r.Peek(10)              // посмотреть 10 байт вперёд

// Пропуск
n, err := r.Discard(100)             // пропустить 100 байт

// Сколько данных в буфере
r.Buffered()
```

## bufio.Writer

```go
w := bufio.NewWriter(file)
w := bufio.NewWriterSize(file, 8192)

w.Write(data)
w.WriteByte(b)
w.WriteString(s)
w.WriteRune(r)

// ВАЖНО: не забудь flush!
w.Flush()  // записать буфер в underlying writer

// Сколько места в буфере
w.Available()  // свободно
w.Buffered()   // занято
```

## bufio.Scanner — построчное чтение

```go
scanner := bufio.NewScanner(file)

// По строкам (по умолчанию)
for scanner.Scan() {
    line := scanner.Text()   // string
    // или scanner.Bytes()   // []byte (без копирования)
}
if err := scanner.Err(); err != nil {
    // обработка ошибки
}
```

## Scanner с кастомным разделителем

```go
// По словам
scanner.Split(bufio.ScanWords)

// По рунам
scanner.Split(bufio.ScanRunes)

// По байтам
scanner.Split(bufio.ScanBytes)

// Кастомный split
scanner.Split(func(data []byte, atEOF bool) (advance int, token []byte, err error) {
    // advance — сколько байт пропустить
    // token — найденный токен
    // err — ошибка
})
```

## Увеличение буфера Scanner

```go
scanner := bufio.NewScanner(file)
buf := make([]byte, 64*1024)           // начальный буфер
scanner.Buffer(buf, 1024*1024)         // максимум 1MB на строку
```

## bufio.ReadWriter

```go
rw := bufio.NewReadWriter(
    bufio.NewReader(conn),
    bufio.NewWriter(conn),
)
```

## Паттерны использования

```go
// Чтение файла построчно
func readLines(path string) ([]string, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    var lines []string
    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        lines = append(lines, scanner.Text())
    }
    return lines, scanner.Err()
}

// Запись с буферизацией
func writeLines(path string, lines []string) error {
    file, err := os.Create(path)
    if err != nil {
        return err
    }
    defer file.Close()

    w := bufio.NewWriter(file)
    for _, line := range lines {
        w.WriteString(line)
        w.WriteByte('\n')
    }
    return w.Flush()
}
```

## Senior Tips

1. `Scanner` проще для построчного чтения, `Reader` — для сложных случаев
2. `ReadSlice` возвращает slice буфера — данные перезапишутся при следующем чтении
3. Всегда вызывай `Flush()` для Writer перед закрытием файла
4. Scanner по умолчанию ограничен 64KB на токен — увеличь через `Buffer()`
5. Для больших файлов Scanner эффективнее чем `ReadString`

```go
// ❌ Плохо — ReadSlice без копирования
line, _ := r.ReadSlice('\n')
lines = append(lines, line)  // все lines будут указывать на один буфер!

// ✅ Хорошо — ReadBytes или копирование
line, _ := r.ReadBytes('\n')
lines = append(lines, line)
```
