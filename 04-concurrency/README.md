# Конкурентность и параллелизм в Go

Concurrency is not parallelism. — Rob Pike

- **Конкурентность** — структура программы (работа с несколькими задачами)
- **Параллелизм** — одновременное выполнение (на нескольких CPU)

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [Goroutines](./01-goroutines/) | Легковесные потоки |
| 2 | [Channels](./02-channels/) | Коммуникация между горутинами |
| 3 | [Select](./03-select/) | Мультиплексирование каналов |
| 4 | [Sync примитивы](./04-sync-primitives/) | Mutex, RWMutex, WaitGroup, Once |
| 5 | [Паттерны](./05-patterns/) | Worker pool, Fan-out/Fan-in, Pipeline |
| 6 | [Context](./06-context/) | Отмена и таймауты |
| 7 | [errgroup](./07-errgroup/) | Группы горутин с ошибками |
| 8 | [Race Conditions](./08-race-conditions/) | Гонки данных и как их избежать |
| 9 | [Memory Model](./09-memory-model/) | Модель памяти Go |

## Главные принципы

> Don't communicate by sharing memory; share memory by communicating.

```
Каналы — для коммуникации и координации
Mutex — для защиты состояния
```
