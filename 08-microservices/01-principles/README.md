# Принципы микросервисов

## Характеристики

1. **Single Responsibility** — один сервис = одна бизнес-возможность
2. **Autonomous** — независимая разработка и деплой
3. **Database per Service** — своя БД, нет shared state
4. **Decentralized** — нет единой точки управления
5. **Failure Isolation** — падение одного не роняет всё

## Декомпозиция

### По бизнес-возможностям (рекомендуется)

```
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│   Orders    │  │  Payments   │  │  Shipping   │
│   Service   │  │   Service   │  │   Service   │
└─────────────┘  └─────────────┘  └─────────────┘
      │                │                │
      ▼                ▼                ▼
┌─────────────┐  ┌─────────────┐  ┌─────────────┐
│  Orders DB  │  │ Payments DB │  │ Shipping DB │
└─────────────┘  └─────────────┘  └─────────────┘
```

### По поддоменам (DDD)

```
Bounded Contexts:
- Sales Context → Order Service, Customer Service
- Fulfillment Context → Inventory Service, Shipping Service
- Billing Context → Payment Service, Invoice Service
```

## Размер сервиса

> "Микро" — не про размер кода, а про ответственность

Правила:
- Команда из 2-5 человек может владеть сервисом
- Можно переписать за 2 недели
- Один Bounded Context

## Database per Service

```go
// ❌ Плохо — shared database
// Order Service и Payment Service используют одну БД
// Изменение схемы ломает оба сервиса

// ✅ Хорошо — своя БД
// Order Service → orders_db
// Payment Service → payments_db
// Синхронизация через события
```

## API Gateway

```
┌─────────────────────────────────────────┐
│              API Gateway                │
│  - Routing                              │
│  - Authentication                       │
│  - Rate Limiting                        │
│  - SSL Termination                      │
└─────────────────────────────────────────┘
         │           │           │
         ▼           ▼           ▼
    ┌────────┐  ┌────────┐  ┌────────┐
    │ Users  │  │ Orders │  │Products│
    └────────┘  └────────┘  └────────┘
```

```go
// Простой gateway
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    service := g.router.Match(r.URL.Path)
    
    // Auth
    if err := g.auth.Validate(r); err != nil {
        http.Error(w, "unauthorized", 401)
        return
    }
    
    // Rate limit
    if !g.limiter.Allow(r) {
        http.Error(w, "too many requests", 429)
        return
    }
    
    // Proxy
    g.proxy.Forward(w, r, service)
}
```

## Структура сервиса

```
user-service/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── domain/           # бизнес-логика
│   ├── application/      # use cases
│   ├── infrastructure/   # БД, внешние сервисы
│   └── interfaces/       # HTTP, gRPC handlers
├── api/
│   └── proto/           # gRPC definitions
├── configs/
├── deployments/
│   ├── Dockerfile
│   └── k8s/
├── migrations/
└── go.mod
```

## Anti-patterns

❌ **Distributed Monolith** — сервисы сильно связаны, деплоятся вместе

❌ **Shared Database** — несколько сервисов используют одну БД

❌ **Sync Everywhere** — все вызовы синхронные, каскадные падения

❌ **No Ownership** — непонятно кто отвечает за сервис

## Senior Tips

1. Начни с монолита, выделяй сервисы по мере роста
2. Границы сервисов = границы команд (Conway's Law)
3. Async communication где возможно
4. Каждый сервис — отдельный репозиторий или monorepo с чёткими границами
5. Инвестируй в инфраструктуру: CI/CD, мониторинг, логирование
