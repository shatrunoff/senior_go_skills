# KMP (Knuth-Morris-Pratt)

## Суть алгоритма

Pattern matching за O(n+m) с использованием prefix function (LPS array).

```go
// LPS[i] = длина наибольшего собственного префикса,
// который также является суффиксом pattern[0..i]

func buildLPS(pattern string) []int {
    lps := make([]int, len(pattern))
    length := 0
    i := 1
    
    for i < len(pattern) {
        if pattern[i] == pattern[length] {
            length++
            lps[i] = length
            i++
        } else if length > 0 {
            length = lps[length-1]
        } else {
            lps[i] = 0
            i++
        }
    }
    return lps
}
```

## Идея

При несовпадении не откатываемся в начало паттерна, а используем информацию о уже совпавших символах.

## Сложность

- Time: O(n + m)
- Space: O(m)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Find the Index of the First Occurrence](./kmp.go) | Easy |
| 2 | [Repeated Substring Pattern](./repeated_substring.go) | Easy |
| 3 | [Shortest Palindrome](./shortest_palindrome.go) | Hard |
