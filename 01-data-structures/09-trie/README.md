# Trie (Prefix Tree)

## Суть структуры

Trie — дерево для хранения строк, где каждый узел представляет символ.

```go
type TrieNode struct {
    children [26]*TrieNode
    isEnd    bool
}
```

## Свойства

- **Общие префиксы** хранятся один раз
- **Поиск** за O(m), где m — длина слова
- **Autocomplete** — естественная поддержка

## Сложность операций

| Операция | Сложность |
|----------|-----------|
| Insert | O(m) |
| Search | O(m) |
| StartsWith | O(m) |
| Delete | O(m) |

m — длина слова

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Implement Trie](./trie.go) | Medium |
| 2 | [Word Search II](./word_search.go) | Hard |
| 3 | [Design Add and Search Words](./add_search_word.go) | Medium |
