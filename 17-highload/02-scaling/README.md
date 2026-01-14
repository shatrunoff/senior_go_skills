# Scaling (Масштабирование)

## Vertical vs Horizontal Scaling

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Scaling Strategies                                │
├──────────────────────────────┬──────────────────────────────────────┤
│     Vertical Scaling         │      Horizontal Scaling              │
│     (Scale Up)               │      (Scale Out)                     │
├──────────────────────────────┼──────────────────────────────────────┤
│                              │                                      │
│   ┌─────────────────┐        │   ┌─────┐ ┌─────┐ ┌─────┐          │
│   │                 │        │   │     │ │     │ │     │          │
│   │    Bigger       │        │   │ App │ │ App │ │ App │          │
│   │    Server       │        │   │     │ │     │ │     │          │
│   │                 │        │   └─────┘ └─────┘ └─────┘          │
│   │  More CPU       │        │       │       │       │            │
│   │  More RAM       │        │       └───────┼───────┘            │
│   │  More Disk      │        │           Load Balancer            │
│   │                 │        │                                      │
│   └─────────────────┘        │                                      │
│                              │                                      │
│   + Простота                 │   + Неограниченный рост             │
│   + Нет изменений кода       │   + Отказоустойчивость              │
│   - Есть предел              │   + Экономичнее на масштабе         │
│   - Single point of failure  │   - Сложность                       │
│   - Дорого на масштабе       │   - Требует stateless               │
│                              │                                      │
└──────────────────────────────┴──────────────────────────────────────┘
```

---

## Load Balancing

### Алгоритмы

| Алгоритм | Описание | Когда использовать |
|----------|----------|-------------------|
| Round Robin | По очереди | Одинаковые серверы |
| Weighted Round Robin | С весами | Разная мощность серверов |
| Least Connections | К наименее загруженному | Разная длительность запросов |
| IP Hash | По IP клиента | Sticky sessions |
| Consistent Hashing | Минимизация перераспределения | Кэширование, шардинг |
| Random | Случайный выбор | Простота |

### Layer 4 vs Layer 7

```
┌─────────────────────────────────────────────────────────────────────┐
│   Layer 4 (Transport)        │   Layer 7 (Application)             │
├──────────────────────────────┼──────────────────────────────────────┤
│   • TCP/UDP level            │   • HTTP/HTTPS level                │
│   • Быстрее                  │   • Больше возможностей             │
│   • Меньше функций           │   • Content-based routing           │
│   • HAProxy, AWS NLB         │   • SSL termination                 │
│                              │   • Nginx, AWS ALB, Envoy           │
└──────────────────────────────┴──────────────────────────────────────┘
```

### Health Checks

```yaml
# Kubernetes
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 5

readinessProbe:
  httpGet:
    path: /ready
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 3
```

---

## Database Scaling

### Read Replicas

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Read Replicas                                     │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│                      ┌─────────┐                                    │
│         Writes ────▶ │ Primary │                                    │
│                      └────┬────┘                                    │
│                           │ Replication                             │
│              ┌────────────┼────────────┐                           │
│              ▼            ▼            ▼                            │
│         ┌─────────┐ ┌─────────┐ ┌─────────┐                        │
│         │Replica 1│ │Replica 2│ │Replica 3│                        │
│         └─────────┘ └─────────┘ └─────────┘                        │
│              ▲            ▲            ▲                            │
│              └────────────┴────────────┘                           │
│                      Reads                                          │
│                                                                      │
│   + Масштабирование чтения                                          │
│   + Отказоустойчивость                                              │
│   - Replication lag                                                 │
│   - Eventual consistency                                            │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Sharding (Partitioning)

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Sharding Strategies                               │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Range-based                Hash-based              Directory      │
│   ┌─────────────┐           ┌─────────────┐        ┌─────────────┐ │
│   │ A-M → Shard1│           │hash(key) %N │        │ Lookup table│ │
│   │ N-Z → Shard2│           │  → Shard    │        │ key → shard │ │
│   └─────────────┘           └─────────────┘        └─────────────┘ │
│                                                                      │
│   + Простота                + Равномерное          + Гибкость      │
│   + Range queries           распределение          + Любая логика  │
│   - Hot spots              - Нет range queries    - Доп. lookup   │
│   - Неравномерность        - Resharding сложен    - SPOF          │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Shard Key выбор

**Хороший shard key:**
- Высокая кардинальность
- Равномерное распределение
- Часто используется в запросах
- Не меняется

**Примеры:**
- user_id для user-specific данных
- tenant_id для multi-tenant
- geo_region для географических данных

### Проблемы шардинга

| Проблема | Описание | Решение |
|----------|----------|---------|
| Cross-shard queries | Запросы к нескольким шардам | Денормализация, scatter-gather |
| Cross-shard transactions | Транзакции между шардами | Saga, 2PC, избегать |
| Resharding | Добавление/удаление шардов | Consistent hashing, virtual shards |
| Hot shards | Неравномерная нагрузка | Лучший shard key, splitting |

---

## Stateless Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Stateless vs Stateful                             │
├──────────────────────────────┬──────────────────────────────────────┤
│         Stateful             │         Stateless                    │
├──────────────────────────────┼──────────────────────────────────────┤
│   • Session в памяти         │   • Session в Redis/DB              │
│   • Sticky sessions          │   • Любой сервер может обработать   │
│   • Сложнее масштабировать   │   • Легко масштабировать            │
│   • Потеря данных при падении│   • Нет потери при падении          │
└──────────────────────────────┴──────────────────────────────────────┘
```

**Как сделать stateless:**
- Sessions → Redis/Database
- Files → Object Storage (S3)
- Cache → Distributed cache (Redis)
- Config → Environment variables / Config service

---

## Async Processing

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Async Architecture                                │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Synchronous                    Asynchronous                       │
│   ┌─────┐    ┌─────┐            ┌─────┐    ┌─────┐    ┌─────┐     │
│   │ API │───▶│ DB  │            │ API │───▶│Queue│───▶│Worker│    │
│   └─────┘    └─────┘            └─────┘    └─────┘    └─────┘     │
│      │                             │                      │         │
│      │ Ждёт ответа                 │ Сразу отвечает       │         │
│      ▼                             ▼                      ▼         │
│   Response                      202 Accepted           Process      │
│                                                                      │
│   Когда async:                                                      │
│   • Долгие операции (email, отчёты)                                │
│   • Независимые задачи                                              │
│   • Пиковые нагрузки (сглаживание)                                 │
│   • Retry логика                                                    │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## CDN и Edge

```
┌─────────────────────────────────────────────────────────────────────┐
│                    CDN Architecture                                  │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   User (Europe)              User (Asia)              User (US)     │
│        │                          │                        │        │
│        ▼                          ▼                        ▼        │
│   ┌─────────┐               ┌─────────┐              ┌─────────┐   │
│   │  Edge   │               │  Edge   │              │  Edge   │   │
│   │ Europe  │               │  Asia   │              │   US    │   │
│   └────┬────┘               └────┬────┘              └────┬────┘   │
│        │                         │                        │        │
│        └─────────────────────────┼────────────────────────┘        │
│                                  │                                  │
│                           ┌──────┴──────┐                          │
│                           │   Origin    │                          │
│                           │   Server    │                          │
│                           └─────────────┘                          │
│                                                                      │
│   Что кэшировать на CDN:                                           │
│   • Static assets (JS, CSS, images)                                │
│   • API responses (с правильными headers)                          │
│   • HTML (для статических страниц)                                 │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Auto Scaling

### Метрики для scaling

| Метрика | Описание | Пример |
|---------|----------|--------|
| CPU | Утилизация CPU | Scale up при > 70% |
| Memory | Использование памяти | Scale up при > 80% |
| Request count | Количество запросов | Scale по RPS |
| Queue depth | Длина очереди | Scale workers |
| Custom | Бизнес-метрики | Active users |

### Kubernetes HPA

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: myapp
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: myapp
  minReplicas: 2
  maxReplicas: 20
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300
```

---

## Вопросы на собеседовании

1. **Разница между vertical и horizontal scaling?**
   - Vertical: увеличение мощности одного сервера
   - Horizontal: добавление серверов
   - Vertical проще, но имеет предел
   - Horizontal требует stateless архитектуры

2. **Как выбрать shard key?**
   - Высокая кардинальность
   - Равномерное распределение
   - Часто в запросах
   - Не меняется
   - Пример: user_id, tenant_id

3. **Что такое consistent hashing?**
   - Минимизирует перераспределение при изменении количества нод
   - Используется в кэшировании, шардинге
   - При добавлении ноды перемещается только часть данных

4. **Как масштабировать базу данных?**
   - Read replicas для чтения
   - Sharding для записи
   - Caching для снижения нагрузки
   - Connection pooling

5. **Что такое replication lag?**
   - Задержка между primary и replica
   - Приводит к stale reads
   - Решения: read-your-writes, causal consistency

6. **Как сделать приложение stateless?**
   - Sessions в Redis/DB
   - Files в Object Storage
   - Не хранить состояние в памяти
   - Конфигурация через env/config service

7. **Когда использовать async processing?**
   - Долгие операции
   - Независимые задачи
   - Сглаживание пиков
   - Retry логика

8. **Что такое backpressure?**
   - Механизм защиты от перегрузки
   - Consumer сообщает producer замедлиться
   - Bounded queues, rate limiting

9. **Как работает CDN?**
   - Edge серверы близко к пользователям
   - Кэширование статики
   - Снижение latency и нагрузки на origin

10. **Проблемы cross-shard queries?**
    - Медленнее (scatter-gather)
    - Нет транзакций
    - Решения: денормализация, правильный shard key

11. **Что такое hot partition?**
    - Один шард получает непропорционально много нагрузки
    - Причина: плохой shard key
    - Решение: лучший ключ, splitting

12. **Как выбрать алгоритм load balancing?**
    - Round Robin: одинаковые серверы
    - Least Connections: разная длительность запросов
    - IP Hash: sticky sessions
    - Consistent Hashing: кэширование
