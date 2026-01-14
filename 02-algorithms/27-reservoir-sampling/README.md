# Reservoir Sampling

## Суть алгоритма

Выбор k случайных элементов из потока неизвестного размера с равной вероятностью.

```go
// Для k=1:
func sample(stream []int) int {
    result := stream[0]
    for i := 1; i < len(stream); i++ {
        // С вероятностью 1/(i+1) заменяем результат
        if rand.Intn(i+1) == 0 {
            result = stream[i]
        }
    }
    return result
}
```

## Доказательство корректности

Для элемента i вероятность быть выбранным:
- P(выбран на шаге i) * P(не заменён на шагах i+1..n)
- = 1/i * i/(i+1) * (i+1)/(i+2) * ... * (n-1)/n = 1/n

## Применение

- Выборка из больших файлов
- Streaming data
- Random sampling без знания размера

## Сложность

- Time: O(n)
- Space: O(k)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Linked List Random Node](./reservoir.go) | Medium |
| 2 | [Random Pick Index](./reservoir.go) | Medium |
