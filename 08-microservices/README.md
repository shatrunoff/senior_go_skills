# Микросервисная архитектура

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [Принципы](./01-principles/) | Когда использовать, декомпозиция |
| 2 | [Коммуникация](./02-communication/) | Sync/Async, gRPC, Events |
| 3 | [Service Discovery](./03-service-discovery/) | Consul, Kubernetes DNS |
| 4 | [Resilience](./04-resilience/) | Circuit Breaker, Retry, Timeout |
| 5 | [Observability](./05-observability/) | Logging, Metrics, Tracing |
| 6 | [Deployment](./06-deployment/) | Docker, Kubernetes, CI/CD |
| 7 | [Security](./07-security/) | mTLS, Auth, Secrets |

## Монолит vs Микросервисы

| Монолит | Микросервисы |
|---------|--------------|
| Простой деплой | Независимый деплой |
| Простая отладка | Сложная отладка |
| Единая БД | Database per service |
| Вертикальное масштабирование | Горизонтальное масштабирование |
| Единый стек | Polyglot |

## Когда микросервисы

✅ Да:
- Большая команда (>10 разработчиков)
- Разные требования к масштабированию
- Независимые релизы
- Разные технологии для разных задач

❌ Нет:
- Маленькая команда
- Стартап / MVP
- Неясные границы домена
- Нет DevOps культуры
