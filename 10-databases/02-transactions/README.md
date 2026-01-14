# Транзакции и консистентность

## ACID

### Atomicity (Атомарность)
Транзакция выполняется полностью или не выполняется вовсе. Нет частичного выполнения.

**Пример:** перевод денег — либо списание И зачисление, либо ничего.

### Consistency (Согласованность)
Транзакция переводит БД из одного валидного состояния в другое. Все constraints соблюдены.

### Isolation (Изолированность)
Параллельные транзакции не влияют друг на друга. Результат как при последовательном выполнении.

### Durability (Долговечность)
После COMMIT данные сохранены даже при сбое. Обеспечивается WAL (Write-Ahead Log).

## Аномалии параллельного доступа

### Dirty Read (Грязное чтение)
Транзакция читает незакоммиченные данные другой транзакции.

```
T1: UPDATE accounts SET balance = 0 WHERE id = 1
T2: SELECT balance FROM accounts WHERE id = 1  → 0
T1: ROLLBACK
-- T2 прочитал данные, которых никогда не было
```

### Non-Repeatable Read (Неповторяемое чтение)
Повторный SELECT возвращает другие данные.

```
T1: SELECT balance FROM accounts WHERE id = 1  → 100
T2: UPDATE accounts SET balance = 50 WHERE id = 1
T2: COMMIT
T1: SELECT balance FROM accounts WHERE id = 1  → 50 (изменилось!)
```

### Phantom Read (Фантомное чтение)
Появляются новые строки, удовлетворяющие условию.

```
T1: SELECT * FROM accounts WHERE balance > 100  → 5 строк
T2: INSERT INTO accounts (balance) VALUES (200)
T2: COMMIT
T1: SELECT * FROM accounts WHERE balance > 100  → 6 строк (фантом!)
```

### Lost Update (Потерянное обновление)
Одна транзакция перезаписывает изменения другой.

```
T1: SELECT balance FROM accounts  → 100
T2: SELECT balance FROM accounts  → 100
T1: UPDATE SET balance = 100 + 50 = 150
T2: UPDATE SET balance = 100 + 30 = 130  -- потеряли +50 от T1!
```

## Уровни изоляции

| Уровень | Dirty Read | Non-Repeatable | Phantom |
|---------|------------|----------------|---------|
| Read Uncommitted | ✓ | ✓ | ✓ |
| Read Committed | ✗ | ✓ | ✓ |
| Repeatable Read | ✗ | ✗ | ✓* |
| Serializable | ✗ | ✗ | ✗ |

*PostgreSQL предотвращает phantom reads на Repeatable Read.

### Read Committed (PostgreSQL default)
- Видит только закоммиченные данные
- Каждый SELECT видит snapshot на момент выполнения
- Подходит для большинства случаев

### Repeatable Read
- Видит snapshot на момент начала транзакции
- Повторный SELECT возвращает те же данные
- Конфликт при попытке изменить данные, изменённые другой транзакцией

### Serializable
- Полная изоляция, как последовательное выполнение
- Может откатить транзакцию при конфликте
- Нужен retry механизм

## Блокировки

### Pessimistic Locking (Пессимистичная)
Блокируем данные перед изменением.

**SELECT FOR UPDATE** — эксклюзивная блокировка строки до конца транзакции.

**Когда использовать:**
- Высокая вероятность конфликта
- Критичные операции (финансы)

**Проблема:** deadlocks, снижение throughput.

### Optimistic Locking (Оптимистичная)
Не блокируем, но проверяем при сохранении.

**Реализация:** колонка `version` или `updated_at`.
```sql
UPDATE users SET name = 'New', version = version + 1 
WHERE id = 1 AND version = 5
```
Если `affected_rows = 0` — конфликт, retry.

**Когда использовать:**
- Низкая вероятность конфликта
- Read-heavy нагрузка

## Deadlock

Взаимная блокировка: T1 ждёт T2, T2 ждёт T1.

```
T1: UPDATE accounts WHERE id = 1  (lock row 1)
T2: UPDATE accounts WHERE id = 2  (lock row 2)
T1: UPDATE accounts WHERE id = 2  (wait for T2)
T2: UPDATE accounts WHERE id = 1  (wait for T1) → DEADLOCK
```

**Решения:**
1. Упорядочить доступ к ресурсам (всегда в одном порядке)
2. Короткие транзакции
3. Retry при deadlock

## Типовые вопросы

### Q: Объясните уровни изоляции транзакций
**A:** Определяют какие аномалии допустимы. Read Committed — видим только закоммиченные данные. Repeatable Read — snapshot на начало транзакции. Serializable — полная изоляция с возможным откатом.

### Q: Как избежать lost update?
**A:** 
1. SELECT FOR UPDATE (pessimistic)
2. Optimistic locking с version
3. Serializable isolation

### Q: Что такое deadlock и как его избежать?
**A:** Взаимная блокировка транзакций. Избежать: упорядочить доступ к ресурсам, короткие транзакции, таймауты.

### Q: Разница между pessimistic и optimistic locking?
**A:** Pessimistic блокирует заранее (SELECT FOR UPDATE), гарантирует доступ, но снижает throughput. Optimistic проверяет при сохранении (version), лучше для read-heavy, но нужен retry.

### Q: Когда использовать Serializable?
**A:** Когда нужна полная консистентность и готовы к retry. Финансовые операции, бронирование. Дороже по производительности.

### Q: Что такое MVCC?
**A:** Multi-Version Concurrency Control. Каждая транзакция видит свой snapshot данных. Читатели не блокируют писателей. PostgreSQL хранит несколько версий строки.
