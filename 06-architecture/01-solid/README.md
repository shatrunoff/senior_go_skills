# SOLID принципы

## S — Single Responsibility

Один класс/модуль — одна причина для изменения.

```go
// ❌ Плохо — две ответственности
type User struct {
    Name string
}

func (u *User) Save() error {
    // сохранение в БД — это другая ответственность
}

// ✅ Хорошо — разделение
type User struct {
    Name string
}

type UserRepository interface {
    Save(u *User) error
}
```

## O — Open/Closed

Открыт для расширения, закрыт для модификации.

```go
// ❌ Плохо — нужно менять код при добавлении типа
func calculateArea(shape string, params ...float64) float64 {
    switch shape {
    case "circle":
        return math.Pi * params[0] * params[0]
    case "rectangle":
        return params[0] * params[1]
    }
    return 0
}

// ✅ Хорошо — расширяем через интерфейс
type Shape interface {
    Area() float64
}

type Circle struct{ Radius float64 }
func (c Circle) Area() float64 { return math.Pi * c.Radius * c.Radius }

type Rectangle struct{ Width, Height float64 }
func (r Rectangle) Area() float64 { return r.Width * r.Height }

func calculateArea(s Shape) float64 {
    return s.Area()
}
```

## L — Liskov Substitution

Подтипы должны быть заменяемы базовыми типами.

```go
// ❌ Плохо — нарушение контракта
type Bird interface {
    Fly()
}

type Penguin struct{}
func (p Penguin) Fly() { panic("can't fly!") }  // нарушение LSP

// ✅ Хорошо — правильная иерархия
type Bird interface {
    Move()
}

type FlyingBird interface {
    Bird
    Fly()
}

type Penguin struct{}
func (p Penguin) Move() { /* swim */ }

type Sparrow struct{}
func (s Sparrow) Move() { s.Fly() }
func (s Sparrow) Fly()  { /* fly */ }
```

## I — Interface Segregation

Много специфичных интерфейсов лучше одного общего.

```go
// ❌ Плохо — толстый интерфейс
type Worker interface {
    Work()
    Eat()
    Sleep()
}

// Робот не ест и не спит
type Robot struct{}
func (r Robot) Work() { }
func (r Robot) Eat()  { panic("robots don't eat") }
func (r Robot) Sleep() { panic("robots don't sleep") }

// ✅ Хорошо — тонкие интерфейсы
type Worker interface {
    Work()
}

type Eater interface {
    Eat()
}

type Sleeper interface {
    Sleep()
}

type Human struct{}
func (h Human) Work()  { }
func (h Human) Eat()   { }
func (h Human) Sleep() { }

type Robot struct{}
func (r Robot) Work() { }
```

## D — Dependency Inversion

Зависимость от абстракций, не от конкретных реализаций.

```go
// ❌ Плохо — зависимость от конкретики
type UserService struct {
    db *sql.DB  // конкретная реализация
}

func (s *UserService) GetUser(id int) (*User, error) {
    return s.db.Query(...)  // привязка к SQL
}

// ✅ Хорошо — зависимость от абстракции
type UserRepository interface {
    GetByID(id int) (*User, error)
}

type UserService struct {
    repo UserRepository  // абстракция
}

func (s *UserService) GetUser(id int) (*User, error) {
    return s.repo.GetByID(id)
}

// Реализации
type PostgresUserRepo struct { db *sql.DB }
type MongoUserRepo struct { client *mongo.Client }
type MockUserRepo struct { users map[int]*User }
```

## SOLID в Go

Go не имеет классов, но принципы применимы:

| Принцип | В Go |
|---------|------|
| SRP | Маленькие пакеты, одна ответственность |
| OCP | Интерфейсы для расширения |
| LSP | Имплицитные интерфейсы |
| ISP | Маленькие интерфейсы (1-3 метода) |
| DIP | Принимай интерфейсы, возвращай структуры |

## Senior Tips

1. В Go интерфейсы определяет потребитель, не провайдер
2. Маленькие интерфейсы — идиоматичный Go
3. "Accept interfaces, return structs"
4. Не создавай интерфейс пока нет двух реализаций
5. Композиция вместо наследования
