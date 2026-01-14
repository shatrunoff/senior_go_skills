# Sliding Window

## Суть техники

Поддержание "окна" фиксированного или переменного размера при проходе по массиву/строке.

## Паттерны

1. **Fixed size** — окно фиксированного размера k
2. **Variable size** — расширяем/сужаем по условию
3. **With hash map** — подсчёт элементов в окне

## Шаблон

```go
func slidingWindow(s string) int {
    window := make(map[byte]int)
    left := 0
    res := 0
    
    for right := 0; right < len(s); right++ {
        // Добавляем элемент в окно
        window[s[right]]++
        
        // Сужаем окно пока условие нарушено
        for /* условие нарушено */ {
            window[s[left]]--
            left++
        }
        
        // Обновляем результат
        res = max(res, right-left+1)
    }
    return res
}
```

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Best Time to Buy and Sell Stock](./best_time_stock.go) | Easy |
| 2 | [Longest Substring Without Repeating](./longest_substring.go) | Medium |
| 3 | [Longest Repeating Character Replacement](./longest_repeating.go) | Medium |
| 4 | [Minimum Window Substring](./min_window.go) | Hard |
| 5 | [Permutation in String](./permutation_string.go) | Medium |
