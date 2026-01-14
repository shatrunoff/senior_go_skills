# Debugging в Go

## Delve - Go Debugger

Delve (dlv) - основной дебаггер для Go. Понимает горутины, каналы и другие Go-специфичные конструкции.

### Установка

```bash
go install github.com/go-delve/delve/cmd/dlv@latest
```

### Основные команды

```bash
# Запуск с дебаггером
dlv debug ./cmd/server

# Attach к запущенному процессу
dlv attach <pid>

# Дебаг тестов
dlv test ./pkg/service

# Дебаг конкретного теста
dlv test ./pkg/service -- -test.run TestMyFunction
```

### Команды внутри dlv

```
# Breakpoints
break main.go:42          # По файлу и строке
break main.main           # По имени функции
break mypackage.MyFunc    # По пакету и функции
breakpoints               # Список breakpoints
clear 1                   # Удалить breakpoint #1
clearall                  # Удалить все

# Выполнение
continue (c)              # Продолжить до следующего breakpoint
next (n)                  # Следующая строка (step over)
step (s)                  # Войти в функцию (step into)
stepout (so)              # Выйти из функции (step out)
restart (r)               # Перезапустить

# Просмотр
print (p) varname         # Значение переменной
locals                    # Все локальные переменные
args                      # Аргументы функции
whatis varname            # Тип переменной
list                      # Показать код вокруг текущей позиции

# Горутины
goroutines                # Список всех горутин
goroutine <id>            # Переключиться на горутину
stack                     # Stack trace текущей горутины

# Выход
exit (q)                  # Выход
```

### Пример сессии

```bash
$ dlv debug ./cmd/server

(dlv) break main.go:25
Breakpoint 1 set at 0x4a2b3c for main.main() ./main.go:25

(dlv) continue
> main.main() ./main.go:25 (hits goroutine(1):1 total:1)
    20:     func main() {
    21:         cfg := config.Load()
    22:         
    23:         db, err := database.Connect(cfg.DatabaseURL)
    24:         if err != nil {
=>  25:             log.Fatal(err)
    26:         }

(dlv) print cfg
*config.Config {
    DatabaseURL: "postgres://localhost/mydb",
    Port: 8080,
    Debug: true,
}

(dlv) next
> main.main() ./main.go:28

(dlv) print db
*sql.DB {
    ...
}
```

---

## Conditional Breakpoints

```
# Остановиться только если условие истинно
break main.go:50
condition 1 i > 100

# Или сразу
break main.go:50 i > 100

# Breakpoint с количеством срабатываний
break main.go:50
on 1 goroutine          # Показать горутину при срабатывании
```

---

## Дебаг в IDE

### VS Code (launch.json)

```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch Package",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}/cmd/server",
            "env": {
                "DATABASE_URL": "postgres://localhost/testdb"
            },
            "args": ["-config", "config.yaml"]
        },
        {
            "name": "Debug Test",
            "type": "go",
            "request": "launch",
            "mode": "test",
            "program": "${workspaceFolder}/pkg/service",
            "args": ["-test.run", "TestMyFunction"]
        },
        {
            "name": "Attach to Process",
            "type": "go",
            "request": "attach",
            "mode": "local",
            "processId": 0  // Будет запрошен при запуске
        }
    ]
}
```

### GoLand

- Breakpoints: клик на левой панели
- Debug: Run → Debug
- Evaluate Expression: Alt+F8
- Watches: добавление переменных для отслеживания

---

## Race Detector

Встроенный инструмент для обнаружения data races.

### Использование

```bash
# При запуске
go run -race ./cmd/server

# При тестировании
go test -race ./...

# При сборке
go build -race -o myapp ./cmd/server
```

### Пример race condition

```go
package main

var counter int

func main() {
    for i := 0; i < 1000; i++ {
        go func() {
            counter++ // DATA RACE!
        }()
    }
}
```

### Вывод race detector

```
==================
WARNING: DATA RACE
Write at 0x00c0000a4018 by goroutine 7:
  main.main.func1()
      /path/to/main.go:9 +0x38

Previous write at 0x00c0000a4018 by goroutine 6:
  main.main.func1()
      /path/to/main.go:9 +0x38

Goroutine 7 (running) created at:
  main.main()
      /path/to/main.go:8 +0x5c

Goroutine 6 (finished) created at:
  main.main()
      /path/to/main.go:8 +0x5c
==================
```

### Исправление

```go
var (
    counter int
    mu      sync.Mutex
)

func main() {
    for i := 0; i < 1000; i++ {
        go func() {
            mu.Lock()
            counter++
            mu.Unlock()
        }()
    }
}

// Или с atomic
var counter int64

func main() {
    for i := 0; i < 1000; i++ {
        go func() {
            atomic.AddInt64(&counter, 1)
        }()
    }
}
```

### Ограничения race detector

- Замедляет выполнение в 2-20 раз
- Увеличивает потребление памяти в 5-10 раз
- Находит только races, которые произошли во время выполнения
- Не находит потенциальные races

---

## Panic и Stack Traces

### Чтение stack trace

```
panic: runtime error: index out of range [5] with length 3

goroutine 1 [running]:
main.processItems(0xc0000b4000, 0x3, 0x4)
        /path/to/main.go:15 +0x7a
main.main()
        /path/to/main.go:22 +0x85
exit status 2
```

Разбор:
- `goroutine 1 [running]` - горутина #1, состояние running
- `main.processItems(0xc0000b4000, 0x3, 0x4)` - функция и аргументы
- `/path/to/main.go:15` - файл и строка
- `+0x7a` - offset в функции

### Получение stack trace без panic

```go
import "runtime/debug"

func logStackTrace() {
    debug.PrintStack()
}

// Или в строку
func getStackTrace() string {
    return string(debug.Stack())
}
```

### Recover и логирование

```go
func safeHandler(w http.ResponseWriter, r *http.Request) {
    defer func() {
        if err := recover(); err != nil {
            log.Printf("Panic recovered: %v\n%s", err, debug.Stack())
            http.Error(w, "Internal Server Error", 500)
        }
    }()
    
    // Код, который может паниковать
    riskyOperation()
}
```

---

## GODEBUG

Переменная окружения для отладки runtime.

```bash
# Трассировка GC
GODEBUG=gctrace=1 ./myapp

# Трассировка scheduler
GODEBUG=schedtrace=1000 ./myapp  # каждые 1000ms

# Детальная трассировка scheduler
GODEBUG=scheddetail=1,schedtrace=1000 ./myapp

# Трассировка аллокаций
GODEBUG=allocfreetrace=1 ./myapp

# Проверка cgo
GODEBUG=cgocheck=2 ./myapp
```

### Пример вывода gctrace

```
gc 1 @0.012s 2%: 0.026+0.44+0.003 ms clock, 0.21+0.40/0.37/0+0.024 ms cpu, 4->4->0 MB, 5 MB goal, 8 P
```

Разбор:
- `gc 1` - номер GC цикла
- `@0.012s` - время с запуска
- `2%` - процент времени в GC
- `4->4->0 MB` - heap до GC -> heap после mark -> live heap
- `8 P` - количество процессоров

---

## Трассировка выполнения (go tool trace)

```go
import (
    "os"
    "runtime/trace"
)

func main() {
    f, _ := os.Create("trace.out")
    defer f.Close()
    
    trace.Start(f)
    defer trace.Stop()
    
    // Ваш код
    doWork()
}
```

```bash
# Запуск
go run main.go

# Анализ
go tool trace trace.out
```

Trace показывает:
- Goroutine analysis
- Network blocking
- Synchronization blocking
- Syscall blocking
- Scheduler latency

---

## Printf Debugging (когда всё остальное не помогает)

```go
import "fmt"

func complexFunction(data []Item) {
    fmt.Printf("DEBUG: entering complexFunction, len(data)=%d\n", len(data))
    
    for i, item := range data {
        fmt.Printf("DEBUG: processing item %d: %+v\n", i, item)
        
        result := process(item)
        fmt.Printf("DEBUG: result for item %d: %+v\n", i, result)
    }
    
    fmt.Println("DEBUG: exiting complexFunction")
}
```

### Структурированный debug output

```go
import (
    "encoding/json"
    "log"
)

func debugJSON(label string, v any) {
    data, _ := json.MarshalIndent(v, "", "  ")
    log.Printf("DEBUG %s:\n%s\n", label, data)
}

func myFunction(user *User) {
    debugJSON("input user", user)
    // ...
}
```

### Build tags для debug кода

```go
//go:build debug

package main

func debugLog(format string, args ...any) {
    log.Printf("[DEBUG] "+format, args...)
}
```

```go
//go:build !debug

package main

func debugLog(format string, args ...any) {
    // No-op в production
}
```

```bash
# С debug логами
go build -tags=debug

# Без debug логов
go build
```

---

## Дебаг горутин

### Просмотр всех горутин

```go
import (
    "os"
    "runtime/pprof"
)

func dumpGoroutines() {
    pprof.Lookup("goroutine").WriteTo(os.Stdout, 1)
}
```

### Отладка deadlock

```go
// Типичный deadlock
func deadlockExample() {
    var mu1, mu2 sync.Mutex
    
    go func() {
        mu1.Lock()
        time.Sleep(time.Millisecond)
        mu2.Lock() // Ждёт mu2
        mu2.Unlock()
        mu1.Unlock()
    }()
    
    go func() {
        mu2.Lock()
        time.Sleep(time.Millisecond)
        mu1.Lock() // Ждёт mu1 - DEADLOCK!
        mu1.Unlock()
        mu2.Unlock()
    }()
}
```

Go runtime обнаруживает deadlock:
```
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [semacquire]:
sync.runtime_SemacquireMutex(...)
```

### Timeout для обнаружения зависаний

```go
func withTimeout(fn func()) error {
    done := make(chan struct{})
    
    go func() {
        fn()
        close(done)
    }()
    
    select {
    case <-done:
        return nil
    case <-time.After(30 * time.Second):
        // Dump goroutines для анализа
        pprof.Lookup("goroutine").WriteTo(os.Stderr, 1)
        return errors.New("operation timed out")
    }
}
```

---

## Дебаг memory issues

### Поиск утечек памяти

```go
import (
    "net/http"
    _ "net/http/pprof"
)

func main() {
    // Включаем pprof endpoint
    go func() {
        http.ListenAndServe(":6060", nil)
    }()
    
    // Ваше приложение
}
```

```bash
# Heap profile
go tool pprof http://localhost:6060/debug/pprof/heap

# Сравнение двух heap dumps
go tool pprof -base heap1.prof heap2.prof
```

### Отслеживание аллокаций

```go
import "runtime"

func trackAllocs() {
    var m runtime.MemStats
    runtime.ReadMemStats(&m)
    
    fmt.Printf("Alloc = %v MiB\n", m.Alloc/1024/1024)
    fmt.Printf("TotalAlloc = %v MiB\n", m.TotalAlloc/1024/1024)
    fmt.Printf("Sys = %v MiB\n", m.Sys/1024/1024)
    fmt.Printf("NumGC = %v\n", m.NumGC)
}
```

---

## Полезные инструменты

| Инструмент | Назначение |
|------------|------------|
| `dlv` | Интерактивный дебаггер |
| `go test -race` | Race detector |
| `go tool trace` | Execution tracer |
| `go tool pprof` | Profiler |
| `GODEBUG` | Runtime debugging |
| `runtime/debug` | Stack traces, GC control |

---

## Вопросы на собеседовании

1. **Как работает race detector?**
   - Инструментирует код при компиляции
   - Отслеживает доступ к памяти из разных горутин
   - Обнаруживает несинхронизированный доступ
   - Замедляет выполнение, не для production

2. **Как отлаживать deadlock?**
   - Go runtime обнаруживает полный deadlock
   - Для частичных - timeout + dump goroutines
   - Анализ stack traces
   - Проверка порядка захвата locks

3. **Когда использовать delve vs printf debugging?**
   - delve: сложные баги, исследование состояния
   - printf: быстрая проверка, CI/CD, production
   - delve не работает с оптимизированным кодом

4. **Как найти утечку горутин?**
   - pprof goroutine profile
   - Мониторинг runtime.NumGoroutine()
   - Анализ stack traces зависших горутин

5. **Что показывает go tool trace?**
   - Timeline выполнения горутин
   - Блокировки на sync, network, syscalls
   - Работу scheduler
   - GC паузы
