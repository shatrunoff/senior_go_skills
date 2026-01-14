# Binary Tree

## Суть структуры

Бинарное дерево — иерархическая структура, где каждый узел имеет не более двух детей.

```go
type TreeNode struct {
    Val   int
    Left  *TreeNode
    Right *TreeNode
}
```

## Виды обхода

1. **Preorder** (NLR): корень → левый → правый
2. **Inorder** (LNR): левый → корень → правый
3. **Postorder** (LRN): левый → правый → корень
4. **Level order**: по уровням (BFS)

## Сложность операций

| Операция | Average | Worst |
|----------|---------|-------|
| Search | O(n) | O(n) |
| Insert | O(n) | O(n) |
| Delete | O(n) | O(n) |
| Traversal | O(n) | O(n) |

## Ключевые паттерны

1. **Рекурсия** — большинство задач решаются рекурсивно
2. **DFS** — preorder/inorder/postorder
3. **BFS** — level order traversal
4. **Divide & Conquer** — разбиение на подзадачи

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Invert Binary Tree](./invert.go) | Easy |
| 2 | [Maximum Depth](./max_depth.go) | Easy |
| 3 | [Same Tree](./same_tree.go) | Easy |
| 4 | [Binary Tree Level Order](./level_order.go) | Medium |
| 5 | [Lowest Common Ancestor](./lca.go) | Medium |
