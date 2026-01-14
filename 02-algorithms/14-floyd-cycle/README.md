# Floyd's Cycle Detection

## Суть алгоритма

Детекция цикла с помощью двух указателей: slow (1 шаг) и fast (2 шага).

```go
func hasCycle(head *ListNode) bool {
    slow, fast := head, head
    for fast != nil && fast.Next != nil {
        slow = slow.Next
        fast = fast.Next.Next
        if slow == fast {
            return true
        }
    }
    return false
}
```

## Математика

Если цикл есть, fast догонит slow внутри цикла. Для нахождения начала цикла:
1. После встречи сбрасываем slow на head
2. Двигаем оба по 1 шагу — встретятся в начале цикла

## Применение

1. **Linked List Cycle** — есть ли цикл
2. **Find Duplicate** — массив как linked list
3. **Happy Number** — цикл в последовательности

## Сложность

- Time: O(n)
- Space: O(1)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Linked List Cycle](./floyd.go) | Easy |
| 2 | [Linked List Cycle II](./floyd.go) | Medium |
| 3 | [Find the Duplicate Number](./floyd.go) | Medium |
| 4 | [Happy Number](./happy_number.go) | Easy |
