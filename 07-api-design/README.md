# Проектирование API

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [REST](./01-rest/) | RESTful API design |
| 2 | [gRPC](./02-grpc/) | Protocol Buffers, streaming |
| 3 | [OpenAPI](./03-openapi/) | Документация и генерация |
| 4 | [Authentication](./04-authentication/) | JWT, OAuth2, API Keys |
| 5 | [Error Handling](./05-error-handling/) | Стандарты ошибок |
| 6 | [Versioning](./06-versioning/) | Стратегии версионирования |
| 7 | [Rate Limiting](./07-rate-limiting/) | Ограничение запросов |

## REST vs gRPC

| Критерий | REST | gRPC |
|----------|------|------|
| Протокол | HTTP/1.1, HTTP/2 | HTTP/2 |
| Формат | JSON, XML | Protobuf |
| Контракт | OpenAPI (опц.) | Proto (обяз.) |
| Streaming | Limited | Full support |
| Browser | Native | Через proxy |
| Tooling | Широкий выбор | Специфичный |
| Производительность | Хорошая | Отличная |

## Когда что использовать

**REST:**
- Public API
- Web/Mobile клиенты
- Простые CRUD операции
- Широкая совместимость

**gRPC:**
- Микросервисы (internal)
- Высокая производительность
- Streaming данных
- Строгие контракты
