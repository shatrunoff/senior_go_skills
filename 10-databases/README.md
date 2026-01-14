# Базы данных — Теория и вопросы для Senior

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [SQL основы](./01-sql/) | Реляционная модель, нормализация |
| 2 | [Транзакции](./02-transactions/) | ACID, уровни изоляции, аномалии |
| 3 | [PostgreSQL](./03-postgresql/) | Архитектура, MVCC, особенности |
| 4 | [Redis](./04-redis/) | Структуры данных, persistence, use cases |
| 5 | [MongoDB](./05-mongodb/) | Документная модель, шардинг |
| 6 | [Migrations](./06-migrations/) | Стратегии миграций |
| 7 | [Connection Pool](./07-connection-pool/) | Управление соединениями |

## SQL vs NoSQL — когда что выбрать

### SQL (PostgreSQL, MySQL)
- Сложные связи между сущностями
- Нужны JOIN'ы и сложные запросы
- ACID критичен (финансы, заказы)
- Данные структурированы и схема стабильна
- Нужна строгая консистентность

### NoSQL
- **Document (MongoDB)**: гибкая схема, вложенные данные, быстрое прототипирование
- **Key-Value (Redis)**: кэш, сессии, счётчики, очереди
- **Wide-Column (Cassandra)**: огромные объёмы, write-heavy, time-series
- **Graph (Neo4j)**: социальные сети, рекомендации, связи между сущностями

## CAP теорема

Распределённая система может гарантировать только 2 из 3:

- **Consistency** — все узлы видят одинаковые данные
- **Availability** — система отвечает на запросы
- **Partition tolerance** — работает при сетевых разрывах

| Система | Выбор |
|---------|-------|
| PostgreSQL | CA (single node) |
| MongoDB | CP (при partition — недоступен) |
| Cassandra | AP (eventual consistency) |
| Redis Cluster | CP |

## BASE vs ACID

**ACID** (SQL):
- Atomicity, Consistency, Isolation, Durability
- Строгие гарантии
- Медленнее, сложнее масштабировать

**BASE** (NoSQL):
- Basically Available, Soft state, Eventually consistent
- Высокая доступность
- Данные могут быть временно неконсистентны
