# container — heap, list, ring

## container/heap — Priority Queue

```go
import "container/heap"

// Реализуй heap.Interface
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // min-heap
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x any) { *h = append(*h, x.(int)) }
func (h *IntHeap) Pop() any {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[:n-1]
    return x
}
```

```go
// Использование
h := &IntHeap{3, 1, 4, 1, 5}
heap.Init(h)           // O(n) — построить heap
heap.Push(h, 2)        // O(log n)
min := heap.Pop(h)     // O(log n) — извлечь минимум
heap.Fix(h, i)         // O(log n) — после изменения h[i]
heap.Remove(h, i)      // O(log n) — удалить элемент
```

## container/list — Двусвязный список

```go
import "container/list"

l := list.New()
e1 := l.PushBack(1)     // добавить в конец
e2 := l.PushFront(0)    // добавить в начало
l.InsertAfter(2, e1)    // вставить после элемента
l.InsertBefore(-1, e2)  // вставить перед элементом
l.Remove(e1)            // удалить элемент
l.MoveToFront(e2)       // переместить в начало
l.MoveToBack(e2)        // переместить в конец

// Итерация
for e := l.Front(); e != nil; e = e.Next() {
    fmt.Println(e.Value)
}

// Обратная итерация
for e := l.Back(); e != nil; e = e.Prev() {
    fmt.Println(e.Value)
}
```

## container/ring — Кольцевой буфер

```go
import "container/ring"

r := ring.New(5)  // кольцо из 5 элементов

// Заполнение
for i := 0; i < r.Len(); i++ {
    r.Value = i
    r = r.Next()
}

// Итерация
r.Do(func(v any) {
    fmt.Println(v)
})

// Навигация
r.Next()          // следующий
r.Prev()          // предыдущий
r.Move(3)         // сдвинуться на 3 позиции

// Операции
r.Link(s)         // соединить два кольца
r.Unlink(3)       // отсоединить 3 элемента
```

## Когда что использовать

| Структура | Когда использовать |
|-----------|-------------------|
| `heap` | Priority queue, top-K элементов, merge K sorted lists |
| `list` | Частые вставки/удаления в середине, LRU cache |
| `ring` | Циклический буфер, round-robin, история последних N |

## Senior Tips

1. `heap` — не thread-safe, оборачивай в mutex
2. `list.Element` хранит указатель на список — не используй после Remove
3. Для простых случаев slice + sort эффективнее heap
4. Ring редко нужен — обычно достаточно slice с индексом % len
