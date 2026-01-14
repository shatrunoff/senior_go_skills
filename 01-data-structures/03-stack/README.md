# Stack

## Суть структуры

Stack — LIFO (Last In, First Out) структура данных.

```go
// В Go используем slice как stack
type Stack []int

func (s *Stack) Push(v int) { *s = append(*s, v) }
func (s *Stack) Pop() int   { v := (*s)[len(*s)-1]; *s = (*s)[:len(*s)-1]; return v }
func (s *Stack) Top() int   { return (*s)[len(*s)-1] }
func (s *Stack) Empty() bool { return len(*s) == 0 }
```

## Сложность операций

| Операция | Сложность |
|----------|-----------|
| Push | O(1)* |
| Pop | O(1) |
| Top/Peek | O(1) |
| IsEmpty | O(1) |

*амортизированная

## Ключевые паттерны

1. **Matching brackets** — проверка скобок
2. **Monotonic stack** — next greater/smaller element
3. **Expression evaluation** — калькулятор
4. **DFS iterative** — замена рекурсии

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Valid Parentheses](./valid_parentheses.go) | Easy |
| 2 | [Min Stack](./min_stack.go) | Medium |
| 3 | [Daily Temperatures](./daily_temperatures.go) | Medium |
| 4 | [Evaluate RPN](./eval_rpn.go) | Medium |
| 5 | [Largest Rectangle in Histogram](./largest_rectangle.go) | Hard |
