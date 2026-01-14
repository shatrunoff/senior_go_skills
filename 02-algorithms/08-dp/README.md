# Dynamic Programming

## Суть техники

Разбиение задачи на подзадачи с сохранением результатов для избежания повторных вычислений.

## Признаки DP задачи

1. **Optimal substructure** — оптимальное решение строится из оптимальных решений подзадач
2. **Overlapping subproblems** — одни и те же подзадачи решаются многократно

## Подходы

1. **Top-down (Memoization)** — рекурсия + кэш
2. **Bottom-up (Tabulation)** — итеративно от базовых случаев

## Паттерны

- **1D DP** — dp[i] зависит от предыдущих элементов
- **2D DP** — dp[i][j] для двух измерений
- **Knapsack** — выбор элементов с ограничением
- **LCS/LIS** — подпоследовательности
- **Interval DP** — dp[i][j] для интервала [i, j]

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Climbing Stairs](./climbing_stairs.go) | Easy |
| 2 | [House Robber](./house_robber.go) | Medium |
| 3 | [Coin Change](./coin_change.go) | Medium |
| 4 | [Longest Increasing Subsequence](./lis.go) | Medium |
| 5 | [Longest Common Subsequence](./lcs.go) | Medium |
| 6 | [0/1 Knapsack](./knapsack.go) | Medium |
| 7 | [Edit Distance](./edit_distance.go) | Medium |
