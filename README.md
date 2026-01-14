# Algorithms & Data Structures for Senior Go Developers

Коллекция алгоритмов, структур данных и знаний Go для Senior разработчика.

## Содержание

1. [Структуры данных](./01-data-structures/)
2. [Алгоритмы](./02-algorithms/)
3. [Стандартная библиотека Go](./03-stdlib/)
4. [Конкурентность и параллелизм](./04-concurrency/)
5. [Память, GC, профилирование](./05-memory/)
6. [Архитектура ПО](./06-architecture/)
7. [Проектирование API](./07-api-design/)
8. [Микросервисная архитектура](./08-microservices/)
9. [Сетевое взаимодействие](./09-networking/)
10. [Базы данных](./10-databases/)
11. [Очереди и стриминг](./11-messaging/)
12. [Тестирование и Observability](./12-testing-observability/)
13. [Безопасность](./13-security/)
14. [DevOps (Docker, Kubernetes, CI/CD)](./14-devops/)
15. [Linux](./15-linux/)
16. [Git](./16-git/)
17. [Highload и Distributed Systems](./17-highload/)

---

## Структуры данных

| # | Структура | Описание |
|---|-----------|----------|
| 1 | [Array/Slice](./01-data-structures/01-array/) | Базовая структура, основа всего |
| 2 | [Linked List](./01-data-structures/02-linked-list/) | Односвязный и двусвязный список |
| 3 | [Stack](./01-data-structures/03-stack/) | LIFO структура |
| 4 | [Queue](./01-data-structures/04-queue/) | FIFO структура |
| 5 | [Hash Table](./01-data-structures/05-hash-table/) | O(1) доступ по ключу |
| 6 | [Heap](./01-data-structures/06-heap/) | Priority Queue |
| 7 | [Binary Tree](./01-data-structures/07-binary-tree/) | Базовое дерево |
| 8 | [BST](./01-data-structures/08-bst/) | Binary Search Tree |
| 9 | [Trie](./01-data-structures/09-trie/) | Префиксное дерево |
| 10 | [Graph](./01-data-structures/10-graph/) | Представление графов |
| 11 | [Union-Find](./01-data-structures/11-union-find/) | Disjoint Set |
| 12 | [Segment Tree](./01-data-structures/12-segment-tree/) | Range queries |
| 13 | [Fenwick Tree](./01-data-structures/13-fenwick-tree/) | Binary Indexed Tree |

## Алгоритмы

| # | Алгоритм | Описание |
|---|----------|----------|
| 1 | [Binary Search](./02-algorithms/01-binary-search/) | O(log n) поиск |
| 2 | [Two Pointers](./02-algorithms/02-two-pointers/) | Техника двух указателей |
| 3 | [Sliding Window](./02-algorithms/03-sliding-window/) | Скользящее окно |
| 4 | [DFS](./02-algorithms/04-dfs/) | Depth-First Search |
| 5 | [BFS](./02-algorithms/05-bfs/) | Breadth-First Search |
| 6 | [Topological Sort](./02-algorithms/06-topological-sort/) | Сортировка DAG |
| 7 | [Dijkstra](./02-algorithms/07-dijkstra/) | Кратчайший путь |
| 8 | [Dynamic Programming](./02-algorithms/08-dp/) | Динамическое программирование |
| 9 | [Backtracking](./02-algorithms/09-backtracking/) | Перебор с возвратом |
| 10 | [Merge Sort](./02-algorithms/10-merge-sort/) | O(n log n) стабильная |
| 11 | [Quick Sort](./02-algorithms/11-quick-sort/) | O(n log n) in-place |
| 12 | [Quick Select](./02-algorithms/12-quick-select/) | K-th element O(n) |
| 13 | [Kadane](./02-algorithms/13-kadane/) | Max subarray |
| 14 | [Floyd Cycle](./02-algorithms/14-floyd-cycle/) | Детекция цикла |
| 15 | [KMP](./02-algorithms/15-kmp/) | Pattern matching |
| 16 | [Monotonic Stack](./02-algorithms/16-monotonic-stack/) | Next greater element |
| 17 | [Prefix Sum](./02-algorithms/17-prefix-sum/) | Range sum queries |
| 18 | [Bit Manipulation](./02-algorithms/18-bit-manipulation/) | Битовые операции |
| 19 | [Greedy](./02-algorithms/19-greedy/) | Жадные алгоритмы |
| 20 | [Divide & Conquer](./02-algorithms/20-divide-conquer/) | Разделяй и властвуй |
| 21 | [Bellman-Ford](./02-algorithms/21-bellman-ford/) | Shortest path с негативными весами |
| 22 | [MST](./02-algorithms/22-mst/) | Kruskal & Prim |
| 23 | [Tarjan SCC](./02-algorithms/23-tarjan/) | Strongly Connected Components |
| 24 | [LCA](./02-algorithms/24-lca/) | Lowest Common Ancestor |
| 25 | [Rabin-Karp](./02-algorithms/25-rabin-karp/) | Rolling hash |
| 26 | [Manacher](./02-algorithms/26-manacher/) | Longest palindrome |
| 27 | [Reservoir Sampling](./02-algorithms/27-reservoir-sampling/) | Random sampling |
| 28 | [Dutch Flag](./02-algorithms/28-dutch-flag/) | 3-way partition |
| 29 | [Boyer-Moore](./02-algorithms/29-boyer-moore/) | Majority element |
| 30 | [Matrix Exponentiation](./02-algorithms/30-matrix-exp/) | Fast power |

## Как использовать

```bash
cd 01-data-structures/06-heap
go test -v
```
