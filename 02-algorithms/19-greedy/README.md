# Greedy

## Суть техники

На каждом шаге делаем локально оптимальный выбор, надеясь получить глобально оптимальное решение.

## Когда работает

1. **Greedy choice property** — локальный оптимум ведёт к глобальному
2. **Optimal substructure** — оптимальное решение содержит оптимальные подрешения

## Паттерны

1. **Interval scheduling** — выбор непересекающихся интервалов
2. **Activity selection** — максимум активностей
3. **Huffman coding** — оптимальное кодирование
4. **Fractional knapsack** — дробный рюкзак

## Сложность

Обычно O(n log n) из-за сортировки

## LeetCode задачи

| # | Задача | Сложность |
|---|--------|-----------|
| 1 | [Jump Game](./greedy.go) | Medium |
| 2 | [Jump Game II](./greedy.go) | Medium |
| 3 | [Gas Station](./greedy.go) | Medium |
| 4 | [Non-overlapping Intervals](./intervals.go) | Medium |
| 5 | [Merge Intervals](./intervals.go) | Medium |
| 6 | [Meeting Rooms II](./meeting_rooms.go) | Medium |
