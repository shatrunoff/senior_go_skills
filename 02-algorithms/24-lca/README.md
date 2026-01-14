# Lowest Common Ancestor (LCA)

## Суть задачи

Найти ближайшего общего предка двух узлов в дереве.

## Подходы

### 1. Рекурсивный (для Binary Tree)
```go
func lca(root, p, q *TreeNode) *TreeNode {
    if root == nil || root == p || root == q {
        return root
    }
    left := lca(root.Left, p, q)
    right := lca(root.Right, p, q)
    if left != nil && right != nil {
        return root
    }
    if left != nil { return left }
    return right
}
```

### 2. Binary Lifting (для общих деревьев)
- Preprocess: O(n log n)
- Query: O(log n)

### 3. Euler Tour + RMQ
- Preprocess: O(n)
- Query: O(1)

## Сложность (рекурсивный)

- Time: O(n)
- Space: O(h)

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [LCA of a Binary Tree](./lca.go) | Medium |
| 2 | [LCA of a Binary Search Tree](./lca.go) | Medium |
| 3 | [LCA of Deepest Leaves](./lca_deepest.go) | Medium |
