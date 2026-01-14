# Работа с памятью, GC, профилирование

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [Stack vs Heap](./01-stack-heap/) | Где живут переменные |
| 2 | [Escape Analysis](./02-escape-analysis/) | Когда переменная уходит в heap |
| 3 | [Garbage Collector](./03-garbage-collector/) | Как работает GC в Go |
| 4 | [Memory Leaks](./04-memory-leaks/) | Утечки памяти в Go |
| 5 | [pprof](./05-pprof/) | Профилирование CPU и памяти |
| 6 | [Benchmarks](./06-benchmarks/) | Бенчмарки и измерение производительности |
| 7 | [Optimization](./07-optimization/) | Техники оптимизации |

## Ключевые метрики

```go
var m runtime.MemStats
runtime.ReadMemStats(&m)

m.Alloc      // текущая выделенная память
m.TotalAlloc // всего выделено за время работы
m.Sys        // память от OS
m.NumGC      // количество сборок GC
```
