# unsafe — Низкоуровневые операции

⚠️ **Используй только когда действительно необходимо!**
- Нарушает type safety
- Код может сломаться при обновлении Go
- Не портируется между платформами

## unsafe.Pointer

```go
// Конвертация между типами указателей
var i int64 = 42
p := unsafe.Pointer(&i)
f := (*float64)(p)  // reinterpret cast

// Арифметика указателей
arr := [3]int{1, 2, 3}
p := unsafe.Pointer(&arr[0])
p2 := unsafe.Pointer(uintptr(p) + unsafe.Sizeof(arr[0]))
second := (*int)(p2)  // &arr[1]
```

## unsafe.Sizeof, Alignof, Offsetof

```go
type Example struct {
    a bool   // 1 byte
    b int64  // 8 bytes
    c bool   // 1 byte
}

unsafe.Sizeof(Example{})     // размер структуры (с padding)
unsafe.Alignof(Example{})    // выравнивание
unsafe.Offsetof(Example{}.b) // смещение поля b
```

## String ↔ []byte без копирования

```go
// Go 1.20+ (безопасный способ)
import "unsafe"

func StringToBytes(s string) []byte {
    return unsafe.Slice(unsafe.StringData(s), len(s))
}

func BytesToString(b []byte) string {
    return unsafe.String(unsafe.SliceData(b), len(b))
}

// Старый способ (до Go 1.20)
func stringToBytes(s string) []byte {
    return *(*[]byte)(unsafe.Pointer(&s))
}
```

## unsafe.Slice и unsafe.String (Go 1.20+)

```go
// Создать slice из указателя
ptr := (*byte)(unsafe.Pointer(&data))
slice := unsafe.Slice(ptr, length)

// Создать string из указателя
str := unsafe.String(ptr, length)

// Получить указатель на данные
unsafe.StringData(s)  // *byte
unsafe.SliceData(b)   // *E для []E
```

## Практические применения

### 1. Доступ к приватным полям (хак!)

```go
type secret struct {
    private int
}

s := &secret{private: 42}
p := unsafe.Pointer(s)
privatePtr := (*int)(p)  // первое поле
*privatePtr = 100
```

### 2. Быстрая конвертация типов

```go
// int64 как uint64 без проверок
func Int64ToUint64(i int64) uint64 {
    return *(*uint64)(unsafe.Pointer(&i))
}
```

### 3. Работа с cgo

```go
/*
#include <stdlib.h>
*/
import "C"
import "unsafe"

func example() {
    cs := C.CString("hello")
    defer C.free(unsafe.Pointer(cs))
}
```

## Правила использования unsafe.Pointer

1. `*T1` → `unsafe.Pointer` → `*T2` — конвертация типов
2. `unsafe.Pointer` → `uintptr` — для арифметики
3. `uintptr` → `unsafe.Pointer` — только в той же строке!

```go
// ❌ Опасно — GC может переместить объект
p := unsafe.Pointer(&x)
u := uintptr(p)
// ... GC может сработать здесь
p2 := unsafe.Pointer(u)  // может указывать в никуда!

// ✅ Безопасно — одно выражение
p2 := unsafe.Pointer(uintptr(unsafe.Pointer(&x)) + offset)
```

## Senior Tips

1. Предпочитай `unsafe.Slice`/`unsafe.String` (Go 1.20+) старым хакам
2. Никогда не храни `uintptr` — только для немедленных вычислений
3. String→[]byte без копирования: результат read-only!
4. Тестируй на разных платформах (размеры типов различаются)
5. Документируй каждое использование unsafe

```go
// ❌ Плохо — модификация "неизменяемой" строки
s := "hello"
b := StringToBytes(s)
b[0] = 'H'  // undefined behavior!

// ✅ Хорошо — только чтение
s := "hello"
b := StringToBytes(s)
hash := sha256.Sum256(b)  // только читаем
```

## Альтернативы unsafe

| Задача | Вместо unsafe |
|--------|---------------|
| Конвертация типов | Type assertion, generics |
| Быстрый string↔[]byte | Принять []byte изначально |
| Доступ к приватным полям | Экспортировать или getter |
| Арифметика указателей | Slice индексация |
