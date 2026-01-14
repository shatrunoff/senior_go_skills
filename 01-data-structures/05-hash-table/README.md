# Hash Table

## Суть структуры

Hash Table — структура для хранения пар ключ-значение с O(1) доступом.

```go
// В Go это встроенный map
m := make(map[string]int)
m["key"] = 42
val, ok := m["key"]  // ok = true если ключ существует
delete(m, "key")
```

## Внутреннее устройство Go map

- **Buckets** — массив корзин
- **Hash function** — определяет bucket
- **Overflow buckets** — для коллизий
- **Load factor** — 6.5 элементов на bucket

## Сложность операций

| Операция | Average | Worst |
|----------|---------|-------|
| Insert | O(1) | O(n) |
| Delete | O(1) | O(n) |
| Search | O(1) | O(n) |

## Ключевые паттерны

1. **Counting** — подсчёт частоты
2. **Two Sum pattern** — поиск пары
3. **Set** — map[T]struct{}
4. **Memoization** — кэширование результатов

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Group Anagrams](./group_anagrams.go) | Medium |
| 2 | [Top K Frequent Elements](./top_k_frequent.go) | Medium |
| 3 | [Longest Consecutive Sequence](./longest_consecutive.go) | Medium |
| 4 | [LRU Cache](./lru_cache.go) | Medium |
| 5 | [Subarray Sum Equals K](./subarray_sum_k.go) | Medium |
