# Distributed Systems

## CAP Theorem

```
┌─────────────────────────────────────────────────────────────────────┐
│                    CAP Theorem                                       │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│                      Consistency                                    │
│                          /\                                         │
│                         /  \                                        │
│                        /    \                                       │
│                       / CP   \                                      │
│                      /        \                                     │
│                     /    CA    \                                    │
│                    /            \                                   │
│                   /______________\                                  │
│        Availability              Partition                          │
│                    \            / Tolerance                         │
│                     \    AP    /                                    │
│                      \        /                                     │
│                       \      /                                      │
│                        \    /                                       │
│                         \  /                                        │
│                          \/                                         │
│                                                                      │
│   В распределённой системе при network partition                    │
│   можно выбрать только 2 из 3:                                      │
│                                                                      │
│   CP: Consistency + Partition Tolerance                             │
│       → Отказ от Availability (система недоступна)                  │
│       → Пример: ZooKeeper, etcd, HBase                              │
│                                                                      │
│   AP: Availability + Partition Tolerance                            │
│       → Отказ от Consistency (eventual consistency)                 │
│       → Пример: Cassandra, DynamoDB, CouchDB                        │
│                                                                      │
│   CA: Consistency + Availability                                    │
│       → Невозможно в распределённой системе!                        │
│       → Только single-node (PostgreSQL standalone)                  │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## PACELC Theorem

```
┌─────────────────────────────────────────────────────────────────────┐
│                    PACELC Theorem                                    │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   If Partition (P):                                                 │
│       Choose between Availability (A) and Consistency (C)           │
│                                                                      │
│   Else (E) - normal operation:                                      │
│       Choose between Latency (L) and Consistency (C)                │
│                                                                      │
│   ┌─────────────────────────────────────────────────────────────┐   │
│   │ System          │ P+A/P+C │ E+L/E+C │ Description           │   │
│   ├─────────────────┼─────────┼─────────┼───────────────────────┤   │
│   │ DynamoDB        │   PA    │   EL    │ Availability + Speed  │   │
│   │ Cassandra       │   PA    │   EL    │ Availability + Speed  │   │
│   │ MongoDB         │   PA    │   EC    │ Availability + Consist│   │
│   │ PostgreSQL      │   PC    │   EC    │ Consistency always    │   │
│   │ ZooKeeper       │   PC    │   EC    │ Consistency always    │   │
│   └─────────────────┴─────────┴─────────┴───────────────────────┘   │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Consistency Models

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Consistency Spectrum                              │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Strong ◄─────────────────────────────────────────────► Weak       │
│                                                                      │
│   Linearizable   Sequential   Causal   Eventual   Read-your-writes │
│       │              │          │          │              │         │
│       │              │          │          │              │         │
│   Все видят        Все видят  Причинно   Когда-нибудь   Свои       │
│   одно и то же     один       связанные  сойдётся       записи     │
│   в реальном       порядок    операции                  видны      │
│   времени                     упорядочены               сразу      │
│                                                                      │
│   Latency: High ◄──────────────────────────────────► Low           │
│   Availability: Low ◄──────────────────────────────► High          │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Linearizability (Strong Consistency)

- Все операции выглядят мгновенными
- Все клиенты видят одинаковое состояние
- После записи все читают новое значение
- Самая строгая, самая медленная

### Eventual Consistency

- Если нет новых записей, все реплики сойдутся
- Временно могут быть разные значения
- Высокая доступность и производительность
- Нужна логика разрешения конфликтов

### Causal Consistency

- Причинно связанные операции упорядочены
- A → B означает все видят A до B
- Независимые операции могут быть в разном порядке

---

## Consensus Algorithms

### Зачем нужен консенсус?

- Leader election
- Distributed locks
- Atomic broadcast
- State machine replication

### Raft

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Raft Consensus                                    │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   States: Follower → Candidate → Leader                             │
│                                                                      │
│   ┌──────────┐         ┌──────────┐         ┌──────────┐           │
│   │ Follower │ timeout │Candidate │  wins   │  Leader  │           │
│   │          │────────▶│          │────────▶│          │           │
│   └──────────┘         └──────────┘         └──────────┘           │
│        ▲                    │                    │                  │
│        │                    │ loses              │ heartbeat        │
│        │                    ▼                    │                  │
│        └────────────────────┴────────────────────┘                  │
│                                                                      │
│   Leader Election:                                                  │
│   1. Follower timeout → становится Candidate                       │
│   2. Candidate запрашивает голоса                                   │
│   3. Majority голосов → становится Leader                          │
│   4. Leader отправляет heartbeats                                   │
│                                                                      │
│   Log Replication:                                                  │
│   1. Client → Leader                                                │
│   2. Leader → append to log                                         │
│   3. Leader → replicate to Followers                                │
│   4. Majority confirmed → commit                                    │
│   5. Leader → respond to Client                                     │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Paxos vs Raft

| Аспект | Paxos | Raft |
|--------|-------|------|
| Понятность | Сложный | Простой |
| Leader | Опционально | Обязательный |
| Реализации | Много вариаций | Стандартизирован |
| Использование | Google Spanner | etcd, Consul |

---

## Distributed Transactions

### Two-Phase Commit (2PC)

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Two-Phase Commit                                  │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Coordinator              Participant A         Participant B      │
│       │                         │                     │             │
│       │──── Prepare ───────────▶│                     │             │
│       │──── Prepare ─────────────────────────────────▶│             │
│       │                         │                     │             │
│       │◀─── Vote Yes ──────────│                     │             │
│       │◀─── Vote Yes ─────────────────────────────────│             │
│       │                         │                     │             │
│       │──── Commit ────────────▶│                     │             │
│       │──── Commit ──────────────────────────────────▶│             │
│       │                         │                     │             │
│       │◀─── Ack ───────────────│                     │             │
│       │◀─── Ack ──────────────────────────────────────│             │
│                                                                      │
│   Проблемы:                                                         │
│   • Blocking: если coordinator падает после Prepare                 │
│   • Latency: минимум 2 round-trips                                  │
│   • Single point of failure: coordinator                            │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Saga Pattern

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Saga Pattern                                      │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Choreography (events):                                            │
│   ┌─────┐    ┌─────┐    ┌─────┐    ┌─────┐                        │
│   │ T1  │───▶│ T2  │───▶│ T3  │───▶│ T4  │                        │
│   └─────┘    └─────┘    └─────┘    └─────┘                        │
│      │          │          │          │                             │
│      │          │          │    ✗ Fail                             │
│      │          │          │          │                             │
│   ┌─────┐    ┌─────┐    ┌─────┐      │                             │
│   │ C1  │◀───│ C2  │◀───│ C3  │◀─────┘                             │
│   └─────┘    └─────┘    └─────┘                                    │
│   Compensating transactions                                         │
│                                                                      │
│   Orchestration (coordinator):                                      │
│                    ┌────────────┐                                   │
│                    │Orchestrator│                                   │
│                    └─────┬──────┘                                   │
│              ┌───────────┼───────────┐                             │
│              ▼           ▼           ▼                             │
│          ┌─────┐    ┌─────┐    ┌─────┐                            │
│          │ T1  │    │ T2  │    │ T3  │                            │
│          └─────┘    └─────┘    └─────┘                            │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

**Saga vs 2PC:**
- Saga: eventual consistency, no locks, compensating transactions
- 2PC: strong consistency, blocking, distributed locks

---

## Distributed Locking

### Проблемы

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Distributed Lock Problems                         │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   1. Lock holder dies                                               │
│      → TTL/Lease на lock                                            │
│                                                                      │
│   2. Network partition                                              │
│      → Fencing tokens                                               │
│                                                                      │
│   3. Clock skew                                                     │
│      → Logical clocks, не полагаться на время                       │
│                                                                      │
│   4. Split brain                                                    │
│      → Quorum-based locking                                         │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

### Redlock (Redis)

```
1. Получить текущее время
2. Попытаться получить lock на N Redis нодах
3. Lock получен если:
   - Получен на majority (N/2 + 1) нод
   - Общее время < TTL
4. Если не получен → освободить на всех нодах
```

**Критика Redlock:**
- Зависит от синхронизации времени
- Не безопасен при network delays
- Лучше использовать ZooKeeper/etcd для критичных случаев

### Fencing Tokens

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Fencing Token                                     │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Client A получает lock с token=33                                 │
│   Client A делает долгую операцию                                   │
│   Lock expires                                                      │
│   Client B получает lock с token=34                                 │
│   Client B пишет в storage с token=34                               │
│   Client A пытается писать с token=33                               │
│   Storage отклоняет (33 < 34)                                       │
│                                                                      │
│   Storage должен проверять: new_token > last_token                  │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Clock Synchronization

### Проблемы с физическими часами

- Clock drift: часы идут с разной скоростью
- Clock skew: часы показывают разное время
- NTP не гарантирует точность

### Logical Clocks

**Lamport Timestamps:**
- Каждый процесс имеет счётчик
- При событии: counter++
- При получении сообщения: counter = max(local, received) + 1
- Partial ordering: если a → b, то L(a) < L(b)

**Vector Clocks:**
- Каждый процесс хранит вектор счётчиков
- Позволяет определить causality
- Detect concurrent events

### Hybrid Logical Clocks (HLC)

- Комбинация физического и логического времени
- Используется в CockroachDB, MongoDB

---

## Data Replication

### Replication Strategies

| Стратегия | Описание | Consistency | Latency |
|-----------|----------|-------------|---------|
| Sync | Ждать все реплики | Strong | High |
| Async | Не ждать реплики | Eventual | Low |
| Semi-sync | Ждать одну реплику | Bounded | Medium |
| Quorum | Ждать W из N | Tunable | Tunable |

### Quorum

```
N = total replicas
W = write quorum
R = read quorum

Strong consistency: W + R > N

Примеры (N=3):
- W=2, R=2: strong consistency
- W=1, R=3: fast writes, slow reads
- W=3, R=1: slow writes, fast reads
```

---

## Вопросы на собеседовании

1. **Что такое CAP теорема?**
   - При network partition выбор между Consistency и Availability
   - CP: жертвуем доступностью (ZooKeeper)
   - AP: жертвуем консистентностью (Cassandra)
   - CA невозможно в распределённой системе

2. **Что такое eventual consistency?**
   - Если нет новых записей, все реплики сойдутся
   - Временно могут быть разные значения
   - Нужна логика разрешения конфликтов

3. **Как работает Raft?**
   - Leader election через голосование
   - Log replication от Leader к Followers
   - Commit после подтверждения majority
   - Heartbeats для поддержания leadership

4. **Разница между 2PC и Saga?**
   - 2PC: strong consistency, blocking, coordinator
   - Saga: eventual consistency, compensating transactions
   - Saga лучше для микросервисов

5. **Что такое split brain?**
   - Два лидера в системе из-за network partition
   - Решение: quorum, fencing tokens

6. **Как реализовать distributed lock?**
   - Redis с TTL (простой случай)
   - Redlock (несколько Redis нод)
   - ZooKeeper/etcd (надёжнее)
   - Fencing tokens для безопасности

7. **Что такое vector clocks?**
   - Логические часы для определения causality
   - Каждый процесс хранит вектор счётчиков
   - Позволяет определить concurrent events

8. **Что такое quorum?**
   - Минимальное количество нод для операции
   - W + R > N для strong consistency
   - Позволяет балансировать latency и consistency

9. **Проблемы distributed transactions?**
   - Latency (несколько round-trips)
   - Availability (блокировки)
   - Complexity
   - Лучше избегать или использовать Saga

10. **Что такое linearizability?**
    - Самая строгая consistency
    - Все операции выглядят мгновенными
    - Все клиенты видят одинаковое состояние
    - Дорого по latency

11. **Как обрабатывать конфликты при eventual consistency?**
    - Last-write-wins (LWW)
    - Vector clocks + merge
    - CRDTs (Conflict-free Replicated Data Types)
    - Application-level resolution

12. **Что такое idempotency и зачем?**
    - Повторное выполнение даёт тот же результат
    - Критично для retry логики
    - Реализация: idempotency keys, deduplication

13. **Что такое exactly-once delivery?**
    - Сообщение доставлено ровно один раз
    - Невозможно гарантировать в распределённой системе
    - Реализуется как at-least-once + idempotency

14. **Как масштабировать stateful сервисы?**
    - Sharding по ключу
    - Consistent hashing
    - State externalization (Redis, DB)
    - Sticky sessions (не рекомендуется)

15. **Что такое CRDT?**
    - Conflict-free Replicated Data Types
    - Автоматическое разрешение конфликтов
    - Примеры: G-Counter, PN-Counter, LWW-Register
    - Используется в Riak, Redis CRDT
