# sort — Сортировка и поиск

## Базовая сортировка

```go
// Примитивные типы
sort.Ints([]int{3, 1, 2})           // [1, 2, 3]
sort.Float64s([]float64{3.1, 1.2})  // [1.2, 3.1]
sort.Strings([]string{"b", "a"})    // ["a", "b"]

// Проверка отсортированности
sort.IntsAreSorted([]int{1, 2, 3})  // true
```

## sort.Slice — сортировка с функцией сравнения

```go
people := []Person{{Name: "Bob", Age: 30}, {Name: "Alice", Age: 25}}

// По возрасту
sort.Slice(people, func(i, j int) bool {
    return people[i].Age < people[j].Age
})

// Стабильная сортировка (сохраняет порядок равных)
sort.SliceStable(people, func(i, j int) bool {
    return people[i].Age < people[j].Age
})
```

## sort.Interface — кастомная сортировка

```go
type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }

sort.Sort(ByAge(people))
```

## Обратная сортировка

```go
sort.Sort(sort.Reverse(sort.IntSlice(nums)))
// или
sort.Slice(nums, func(i, j int) bool {
    return nums[i] > nums[j]
})
```

## Бинарный поиск

```go
// Поиск индекса для вставки (slice должен быть отсортирован!)
idx := sort.SearchInts([]int{1, 3, 5, 7}, 4)  // 2

// Универсальный поиск
idx := sort.Search(len(arr), func(i int) bool {
    return arr[i] >= target
})

// Проверка найден ли элемент
if idx < len(arr) && arr[idx] == target {
    // найден
}
```

## sort.Search — мощный инструмент

```go
// Найти первый элемент >= x
sort.Search(n, func(i int) bool { return arr[i] >= x })

// Найти первый элемент > x
sort.Search(n, func(i int) bool { return arr[i] > x })

// Поиск в отсортированном по убыванию
sort.Search(n, func(i int) bool { return arr[i] <= x })
```

## Senior Tips

1. `sort.Slice` — самый удобный способ для большинства случаев
2. `sort.Search` возвращает индекс вставки, не индекс элемента
3. Для стабильности используй `SliceStable` (медленнее)
4. Go 1.21+: `slices.Sort` и `slices.BinarySearch` — generics версии

```go
// Go 1.21+ slices package
import "slices"

slices.Sort(nums)                    // быстрее sort.Ints
slices.SortFunc(people, func(a, b Person) int {
    return a.Age - b.Age
})
idx, found := slices.BinarySearch(nums, target)
```
