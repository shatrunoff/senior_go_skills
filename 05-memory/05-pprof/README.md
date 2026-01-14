# pprof — Профилирование

## Подключение

```go
import _ "net/http/pprof"

func main() {
    go func() {
        log.Println(http.ListenAndServe("localhost:6060", nil))
    }()
    // ...
}
```

## Endpoints

```
/debug/pprof/              — индекс
/debug/pprof/heap          — память
/debug/pprof/goroutine     — горутины
/debug/pprof/profile       — CPU (30s по умолчанию)
/debug/pprof/trace         — execution trace
/debug/pprof/block         — блокировки
/debug/pprof/mutex         — contention mutex
/debug/pprof/allocs        — все аллокации
/debug/pprof/threadcreate  — создание потоков
```

## CPU профилирование

```bash
# Собрать профиль (30 секунд)
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Или из файла
go tool pprof cpu.prof
```

### Команды pprof

```
top           # топ функций по времени
top -cum      # с учётом вызываемых
list funcName # исходный код функции
web           # граф в браузере
png > out.png # сохранить граф
```

## Memory профилирование

```bash
# Текущий heap
go tool pprof http://localhost:6060/debug/pprof/heap

# Все аллокации с запуска
go tool pprof http://localhost:6060/debug/pprof/allocs
```

### Режимы heap

```bash
# По умолчанию: inuse_space (текущая память)
go tool pprof -inuse_space http://localhost:6060/debug/pprof/heap

# Количество объектов
go tool pprof -inuse_objects http://localhost:6060/debug/pprof/heap

# Всего выделено
go tool pprof -alloc_space http://localhost:6060/debug/pprof/heap

# Количество аллокаций
go tool pprof -alloc_objects http://localhost:6060/debug/pprof/heap
```

## Goroutine профилирование

```bash
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

Показывает stack traces всех горутин.

## Block профилирование

Нужно включить:

```go
runtime.SetBlockProfileRate(1)  // 1 = все события
```

```bash
go tool pprof http://localhost:6060/debug/pprof/block
```

## Mutex профилирование

```go
runtime.SetMutexProfileFraction(1)
```

```bash
go tool pprof http://localhost:6060/debug/pprof/mutex
```

## Программный сбор профиля

```go
import "runtime/pprof"

// CPU
f, _ := os.Create("cpu.prof")
pprof.StartCPUProfile(f)
defer pprof.StopCPUProfile()

// Heap
f, _ := os.Create("heap.prof")
pprof.WriteHeapProfile(f)
f.Close()
```

## Trace

```bash
curl -o trace.out http://localhost:6060/debug/pprof/trace?seconds=5
go tool trace trace.out
```

Показывает:
- Scheduling горутин
- GC события
- Syscalls
- Network I/O

## Сравнение профилей

```bash
go tool pprof -base before.prof after.prof
```

## Web UI

```bash
go tool pprof -http=:8080 cpu.prof
```

Открывает интерактивный UI в браузере.

## Flame Graph

```bash
go tool pprof -http=:8080 cpu.prof
# View → Flame Graph
```

## Senior Tips

1. CPU profile: ищи широкие блоки в flame graph
2. Heap profile: `inuse_space` для утечек, `alloc_space` для оптимизации
3. Goroutine profile: много одинаковых стеков = утечка
4. Block profile: где горутины ждут
5. Сравнивай профили до/после изменений

```bash
# Типичный workflow
# 1. Собрать baseline
curl -o before.prof http://localhost:6060/debug/pprof/heap

# 2. Нагрузка / время

# 3. Собрать после
curl -o after.prof http://localhost:6060/debug/pprof/heap

# 4. Сравнить
go tool pprof -base before.prof after.prof
```
