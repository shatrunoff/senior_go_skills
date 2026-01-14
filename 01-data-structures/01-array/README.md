# Array / Slice

## Суть структуры

Slice в Go — это динамический массив с тремя компонентами:
- **ptr** — указатель на underlying array
- **len** — текущая длина
- **cap** — ёмкость (capacity)

```go
// Внутреннее представление slice
type slice struct {
    array unsafe.Pointer
    len   int
    cap   int
}
```

## Сложность операций

| Операция | Сложность |
|----------|-----------|
| Access by index | O(1) |
| Append (есть capacity) | O(1) |
| Append (нет capacity) | O(n) |
| Insert at position | O(n) |
| Delete at position | O(n) |
| Search (unsorted) | O(n) |
| Search (sorted) | O(log n) |

## Ключевые паттерны

1. **Pre-allocation** — всегда указывай capacity если знаешь размер
2. **Copy vs Reference** — slice это reference type
3. **Append gotcha** — append может создать новый underlying array

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Two Sum](./two_sum.go) | Easy |
| 2 | [Contains Duplicate](./contains_duplicate.go) | Easy |
| 3 | [Product of Array Except Self](./product_except_self.go) | Medium |
| 4 | [Maximum Subarray](./max_subarray.go) | Medium |
| 5 | [Merge Intervals](./merge_intervals.go) | Medium |
