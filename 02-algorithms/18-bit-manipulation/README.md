# Bit Manipulation

## Основные операции

| Операция | Символ | Пример |
|----------|--------|--------|
| AND | & | 5 & 3 = 1 |
| OR | \| | 5 \| 3 = 7 |
| XOR | ^ | 5 ^ 3 = 6 |
| NOT | ^ | ^5 = -6 |
| Left shift | << | 5 << 1 = 10 |
| Right shift | >> | 5 >> 1 = 2 |

## Полезные трюки

```go
x & (x-1)     // Убрать младший установленный бит
x & (-x)      // Получить младший установленный бит
x ^ x = 0     // XOR с собой = 0
x ^ 0 = x     // XOR с нулём = x
x & 1         // Проверка чётности
x >> 1        // Деление на 2
x << 1        // Умножение на 2
```

## Сложность

- Time: O(1) для базовых операций
- Space: O(1)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Single Number](./bits.go) | Easy |
| 2 | [Number of 1 Bits](./bits.go) | Easy |
| 3 | [Counting Bits](./bits.go) | Easy |
| 4 | [Missing Number](./bits.go) | Easy |
| 5 | [Sum of Two Integers](./bits.go) | Medium |
| 6 | [Reverse Bits](./reverse_bits.go) | Easy |
| 7 | [Power of Two](./power_of_two.go) | Easy |
