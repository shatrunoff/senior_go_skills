# Highload и Distributed Systems

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [Performance Tuning](./01-performance/) | Оптимизация, профилирование, бенчмарки |
| 2 | [Scaling](./02-scaling/) | Горизонтальное/вертикальное масштабирование |
| 3 | [Fault Tolerance](./03-fault-tolerance/) | Отказоустойчивость, resilience patterns |
| 4 | [Distributed Systems](./04-distributed-systems/) | CAP, консенсус, распределённые алгоритмы |

---

## Обзор

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Highload System Design                            │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Performance          Scalability         Reliability              │
│   ┌─────────┐          ┌─────────┐         ┌─────────┐             │
│   │ Latency │          │Horizontal│         │ Fault   │             │
│   │Throughput│         │ Vertical │         │Tolerance│             │
│   │ Resource│          │ Sharding │         │   HA    │             │
│   └─────────┘          └─────────┘         └─────────┘             │
│                                                                      │
│   ┌─────────────────────────────────────────────────────────────┐   │
│   │                  Distributed Systems                         │   │
│   │  • CAP Theorem    • Consensus    • Consistency Models       │   │
│   │  • Partitioning   • Replication  • Distributed Transactions │   │
│   └─────────────────────────────────────────────────────────────┘   │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

## Ключевые метрики

| Метрика | Описание | Цель |
|---------|----------|------|
| Latency | Время ответа | P50 < 100ms, P99 < 500ms |
| Throughput | Запросов в секунду | Зависит от требований |
| Availability | Время доступности | 99.9% - 99.999% |
| Durability | Сохранность данных | Не потерять данные |
| Consistency | Согласованность | Зависит от требований |

## Вопросы на собеседовании (обзор)

1. Как спроектировать систему на 1M RPS?
2. Что такое CAP теорема?
3. Как обеспечить exactly-once delivery?
4. Разница между горизонтальным и вертикальным масштабированием?
5. Как реализовать distributed lock?
6. Что такое eventual consistency?
7. Как обрабатывать partial failures?
8. Паттерны отказоустойчивости (Circuit Breaker, Retry, Bulkhead)?
9. Как шардировать данные?
10. Что такое consensus и зачем нужен Raft/Paxos?
