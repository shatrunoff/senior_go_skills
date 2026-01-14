# Паттерны конкурентности

## 1. Worker Pool

Ограниченное число воркеров обрабатывают задачи.

```go
func workerPool(numWorkers int, jobs <-chan Job, results chan<- Result) {
    var wg sync.WaitGroup
    
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                results <- process(job)
            }
        }()
    }
    
    wg.Wait()
    close(results)
}
```

## 2. Fan-Out

Одна горутина раздаёт работу нескольким.

```go
func fanOut(input <-chan int, n int) []<-chan int {
    outputs := make([]<-chan int, n)
    
    for i := 0; i < n; i++ {
        out := make(chan int)
        outputs[i] = out
        go func() {
            defer close(out)
            for v := range input {
                out <- process(v)
            }
        }()
    }
    
    return outputs
}
```

## 3. Fan-In

Несколько каналов объединяются в один.

```go
func fanIn(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                out <- v
            }
        }(ch)
    }
    
    go func() {
        wg.Wait()
        close(out)
    }()
    
    return out
}
```

## 4. Pipeline

Цепочка стадий обработки.

```go
func gen(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for _, n := range nums {
            out <- n
        }
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for n := range in {
            out <- n * n
        }
    }()
    return out
}

// Использование
nums := gen(1, 2, 3, 4)
squared := square(nums)
for v := range squared {
    fmt.Println(v)
}
```

## 5. Semaphore

Ограничение параллелизма.

```go
sem := make(chan struct{}, maxConcurrent)

for _, item := range items {
    sem <- struct{}{}  // acquire
    go func(item Item) {
        defer func() { <-sem }()  // release
        process(item)
    }(item)
}

// Дождаться всех
for i := 0; i < cap(sem); i++ {
    sem <- struct{}{}
}
```

## 6. Or-Done Channel

Обёртка для чтения с возможностью отмены.

```go
func orDone(done <-chan struct{}, c <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for {
            select {
            case <-done:
                return
            case v, ok := <-c:
                if !ok {
                    return
                }
                select {
                case out <- v:
                case <-done:
                    return
                }
            }
        }
    }()
    return out
}
```

## 7. Tee Channel

Разделить канал на два.

```go
func tee(in <-chan int) (<-chan int, <-chan int) {
    out1, out2 := make(chan int), make(chan int)
    go func() {
        defer close(out1)
        defer close(out2)
        for v := range in {
            o1, o2 := out1, out2
            for i := 0; i < 2; i++ {
                select {
                case o1 <- v:
                    o1 = nil
                case o2 <- v:
                    o2 = nil
                }
            }
        }
    }()
    return out1, out2
}
```

## 8. Rate Limiter

```go
func rateLimiter(rps int) <-chan struct{} {
    tick := make(chan struct{})
    go func() {
        ticker := time.NewTicker(time.Second / time.Duration(rps))
        defer ticker.Stop()
        for range ticker.C {
            tick <- struct{}{}
        }
    }()
    return tick
}

// Использование
limiter := rateLimiter(10)  // 10 RPS
for req := range requests {
    <-limiter
    go handle(req)
}
```

## 9. Bounded Parallelism

```go
func boundedParallel(items []Item, limit int, fn func(Item) Result) []Result {
    results := make([]Result, len(items))
    sem := make(chan struct{}, limit)
    var wg sync.WaitGroup
    
    for i, item := range items {
        wg.Add(1)
        sem <- struct{}{}
        go func(i int, item Item) {
            defer wg.Done()
            defer func() { <-sem }()
            results[i] = fn(item)
        }(i, item)
    }
    
    wg.Wait()
    return results
}
```

## Senior Tips

1. Pipeline — для streaming обработки
2. Worker Pool — для CPU-bound задач
3. Fan-Out/Fan-In — для I/O-bound задач
4. Всегда закрывай каналы на стороне producer
5. Используй context для отмены всего pipeline
