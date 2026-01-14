# Тестирование и Observability в Go

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [Unit Testing](./01-unit-testing/) | Модульное тестирование, table-driven tests, моки |
| 2 | [Integration Testing](./02-integration-testing/) | Интеграционные тесты, testcontainers |
| 3 | [E2E Testing](./03-e2e-testing/) | End-to-end тестирование |
| 4 | [Debugging](./04-debugging/) | Отладка, delve, race detector |
| 5 | [Logging](./05-logging/) | Структурированное логирование |
| 6 | [Metrics](./06-metrics/) | Prometheus, метрики приложения |
| 7 | [Tracing](./07-tracing/) | Distributed tracing, OpenTelemetry |

---

## Пирамида тестирования

```
        /\
       /  \      E2E Tests (5-10%)
      /----\     - Медленные, дорогие
     /      \    - Проверяют всю систему
    /--------\   
   /          \  Integration Tests (15-25%)
  /------------\ - Проверяют взаимодействие компонентов
 /              \
/----------------\  Unit Tests (65-80%)
                    - Быстрые, изолированные
                    - Основа тестирования
```

## Three Pillars of Observability

```
┌─────────────────────────────────────────────────────────┐
│                    OBSERVABILITY                        │
├─────────────────┬─────────────────┬─────────────────────┤
│     LOGS        │    METRICS      │      TRACES         │
├─────────────────┼─────────────────┼─────────────────────┤
│ Что произошло?  │ Сколько/как     │ Где именно          │
│                 │ часто?          │ проблема?           │
├─────────────────┼─────────────────┼─────────────────────┤
│ • События       │ • Counters      │ • Spans             │
│ • Ошибки        │ • Gauges        │ • Context           │
│ • Debug info    │ • Histograms    │ • Propagation       │
├─────────────────┼─────────────────┼─────────────────────┤
│ ELK, Loki       │ Prometheus      │ Jaeger, Tempo       │
│ CloudWatch      │ Grafana         │ Zipkin              │
└─────────────────┴─────────────────┴─────────────────────┘
```

## Ключевые инструменты Go

| Категория | Инструмент | Назначение |
|-----------|------------|------------|
| Testing | `testing` | Стандартная библиотека |
| Testing | `testify` | Assertions, mocks, suites |
| Testing | `gomock` | Code generation для моков |
| Testing | `testcontainers-go` | Docker контейнеры для тестов |
| Debugging | `delve` | Go debugger |
| Debugging | `go test -race` | Race detector |
| Logging | `slog` | Structured logging (stdlib) |
| Logging | `zap` | High-performance logging |
| Logging | `zerolog` | Zero-allocation logging |
| Metrics | `prometheus/client_golang` | Prometheus клиент |
| Tracing | `opentelemetry-go` | OpenTelemetry SDK |

## Вопросы на собеседовании

1. Как организовать тесты в Go проекте?
2. Разница между unit и integration тестами?
3. Как тестировать код с внешними зависимостями?
4. Что такое table-driven tests и почему они популярны в Go?
5. Как работает race detector?
6. Разница между structured и unstructured logging?
7. Какие типы метрик существуют в Prometheus?
8. Что такое distributed tracing и зачем он нужен?
9. Как реализовать graceful degradation при недоступности observability backend?
10. Как правильно логировать ошибки без утечки sensitive data?
