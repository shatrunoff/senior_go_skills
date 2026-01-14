# Rabin-Karp Algorithm

## Суть алгоритма

Pattern matching с использованием rolling hash.

```go
// Hash function: H = c1*b^(m-1) + c2*b^(m-2) + ... + cm*b^0
// Rolling: H_new = (H_old - c1*b^(m-1)) * b + c_new

func rabinKarp(text, pattern string) int {
    // Compute pattern hash
    patternHash := hash(pattern)
    
    // Compute first window hash
    windowHash := hash(text[:len(pattern)])
    
    for i := 0; i <= len(text)-len(pattern); i++ {
        if windowHash == patternHash {
            if text[i:i+len(pattern)] == pattern {
                return i
            }
        }
        // Roll hash
        if i < len(text)-len(pattern) {
            windowHash = roll(windowHash, text[i], text[i+len(pattern)])
        }
    }
    return -1
}
```

## Преимущества

- Хорош для множественного поиска паттернов
- Легко обобщается на 2D

## Сложность

- Time: O(n + m) average, O(nm) worst
- Space: O(1)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Repeated DNA Sequences](./rabin_karp.go) | Medium |
| 2 | [Longest Duplicate Substring](./longest_duplicate.go) | Hard |
