# Linked List

## Суть структуры

Связный список — последовательность узлов, где каждый узел хранит данные и указатель на следующий (и предыдущий для двусвязного).

```go
// Односвязный
type ListNode struct {
    Val  int
    Next *ListNode
}

// Двусвязный
type DListNode struct {
    Val        int
    Prev, Next *DListNode
}
```

## Сложность операций

| Операция | Singly | Doubly |
|----------|--------|--------|
| Access by index | O(n) | O(n) |
| Insert at head | O(1) | O(1) |
| Insert at tail | O(n)/O(1)* | O(1) |
| Delete head | O(1) | O(1) |
| Delete by node | O(n) | O(1) |
| Search | O(n) | O(n) |

*O(1) если храним указатель на tail

## Ключевые паттерны

1. **Dummy head** — упрощает edge cases
2. **Two pointers** — fast/slow для цикла, середины
3. **Reverse** — итеративно или рекурсивно
4. **Merge** — слияние отсортированных списков

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Reverse Linked List](./reverse.go) | Easy |
| 2 | [Merge Two Sorted Lists](./merge_two.go) | Easy |
| 3 | [Linked List Cycle](./cycle.go) | Easy |
| 4 | [Remove Nth Node From End](./remove_nth.go) | Medium |
| 5 | [Reorder List](./reorder.go) | Medium |
