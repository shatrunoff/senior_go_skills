# Matrix Exponentiation

## Суть техники

Быстрое возведение матрицы в степень для вычисления n-го члена линейной рекуррентности.

```go
// Fibonacci: F(n) = F(n-1) + F(n-2)
// Матричная форма:
// [F(n)  ]   [1 1]^n   [F(1)]
// [F(n-1)] = [1 0]   * [F(0)]

func fibonacci(n int) int {
    if n <= 1 { return n }
    m := Matrix{{1, 1}, {1, 0}}
    result := matPow(m, n-1)
    return result[0][0]
}
```

## Быстрое возведение в степень

```go
func matPow(m Matrix, n int) Matrix {
    result := identity
    for n > 0 {
        if n & 1 == 1 {
            result = multiply(result, m)
        }
        m = multiply(m, m)
        n >>= 1
    }
    return result
}
```

## Применение

- Fibonacci за O(log n)
- Любая линейная рекуррентность
- Подсчёт путей в графе

## Сложность

- Time: O(k³ log n), где k — размер матрицы
- Space: O(k²)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Fibonacci Number](./matrix_exp.go) | Easy |
| 2 | [Climbing Stairs](./matrix_exp.go) | Easy |
| 3 | [Knight Dialer](./knight_dialer.go) | Medium |
