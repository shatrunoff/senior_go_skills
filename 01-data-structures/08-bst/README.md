# Binary Search Tree (BST)

## Суть структуры

BST — бинарное дерево с инвариантом: left < node < right.

```go
type TreeNode struct {
    Val   int
    Left  *TreeNode
    Right *TreeNode
}
```

## Свойства

- **Inorder traversal** даёт отсортированную последовательность
- **Поиск** — идём влево если меньше, вправо если больше
- **Balanced BST** (AVL, Red-Black) гарантирует O(log n)

## Сложность операций

| Операция | Average | Worst (skewed) |
|----------|---------|----------------|
| Search | O(log n) | O(n) |
| Insert | O(log n) | O(n) |
| Delete | O(log n) | O(n) |
| Min/Max | O(log n) | O(n) |

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Validate BST](./validate.go) | Medium |
| 2 | [Kth Smallest Element](./kth_smallest.go) | Medium |
| 3 | [BST Iterator](./iterator.go) | Medium |
| 4 | [Delete Node in BST](./delete.go) | Medium |
| 5 | [Convert Sorted Array to BST](./sorted_array_to_bst.go) | Easy |
