# Benchmarks

## Базовый бенчмарк

```go
// file: foo_test.go
func BenchmarkFoo(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Foo()
    }
}
```

## Запуск

```bash
go test -bench=.                    # все бенчмарки
go test -bench=BenchmarkFoo         # конкретный
go test -bench=. -benchtime=5s      # 5 секунд
go test -bench=. -count=10          # 10 запусков
go test -bench=. -benchmem          # с памятью
```

## Вывод

```
BenchmarkFoo-8    1000000    1234 ns/op    256 B/op    3 allocs/op
```

- `8` — GOMAXPROCS
- `1000000` — количество итераций
- `1234 ns/op` — время на операцию
- `256 B/op` — байт на операцию
- `3 allocs/op` — аллокаций на операцию

## Сброс таймера

```go
func BenchmarkWithSetup(b *testing.B) {
    data := expensiveSetup()  // не учитывается
    
    b.ResetTimer()  // сброс
    
    for i := 0; i < b.N; i++ {
        process(data)
    }
}
```

## Остановка/запуск таймера

```go
func BenchmarkWithPause(b *testing.B) {
    for i := 0; i < b.N; i++ {
        b.StopTimer()
        data := setup()
        b.StartTimer()
        
        process(data)
    }
}
```

## Sub-benchmarks

```go
func BenchmarkProcess(b *testing.B) {
    sizes := []int{10, 100, 1000}
    
    for _, size := range sizes {
        b.Run(fmt.Sprintf("size=%d", size), func(b *testing.B) {
            data := make([]int, size)
            b.ResetTimer()
            
            for i := 0; i < b.N; i++ {
                process(data)
            }
        })
    }
}
```

## Параллельный бенчмарк

```go
func BenchmarkParallel(b *testing.B) {
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            Foo()
        }
    })
}
```

## Отчёт о памяти

```go
func BenchmarkAllocs(b *testing.B) {
    b.ReportAllocs()  // или флаг -benchmem
    
    for i := 0; i < b.N; i++ {
        _ = make([]byte, 1024)
    }
}
```

## Кастомные метрики

```go
func BenchmarkCustom(b *testing.B) {
    var bytes int64
    
    for i := 0; i < b.N; i++ {
        n := process()
        bytes += int64(n)
    }
    
    b.SetBytes(bytes / int64(b.N))  // bytes/op
    b.ReportMetric(float64(bytes)/float64(b.N), "bytes/op")
}
```

## Сравнение результатов

```bash
# Установить benchstat
go install golang.org/x/perf/cmd/benchstat@latest

# Сохранить результаты
go test -bench=. -count=10 > old.txt
# ... изменения ...
go test -bench=. -count=10 > new.txt

# Сравнить
benchstat old.txt new.txt
```

Вывод:
```
name    old time/op  new time/op  delta
Foo-8   1.23µs ± 2%  0.98µs ± 1%  -20.33%  (p=0.000 n=10+10)
```

## Избегай оптимизации компилятором

```go
var result int  // глобальная переменная

func BenchmarkFoo(b *testing.B) {
    var r int
    for i := 0; i < b.N; i++ {
        r = Foo()  // результат используется
    }
    result = r  // предотвращает оптимизацию
}
```

## Профилирование бенчмарка

```bash
go test -bench=BenchmarkFoo -cpuprofile=cpu.prof
go test -bench=BenchmarkFoo -memprofile=mem.prof
go test -bench=BenchmarkFoo -trace=trace.out

go tool pprof cpu.prof
```

## Senior Tips

1. `-count=10` минимум для статистической значимости
2. `benchstat` для сравнения — не глазами
3. Изолируй setup от измеряемого кода
4. Проверяй что компилятор не выкинул код
5. Бенчмаркай на тихой машине (без фоновых процессов)

```bash
# Полный workflow
go test -bench=. -benchmem -count=10 | tee old.txt
# ... оптимизация ...
go test -bench=. -benchmem -count=10 | tee new.txt
benchstat old.txt new.txt
```
