# Authorization в Go

## Модели авторизации

```
┌─────────────────────────────────────────────────────────────────┐
│                    AUTHORIZATION MODELS                          │
├─────────────────┬─────────────────┬─────────────────────────────┤
│      ACL        │      RBAC       │           ABAC              │
├─────────────────┼─────────────────┼─────────────────────────────┤
│ Access Control  │ Role-Based      │ Attribute-Based             │
│ List            │ Access Control  │ Access Control              │
├─────────────────┼─────────────────┼─────────────────────────────┤
│ user:resource   │ user → role →   │ user attrs + resource attrs │
│ → permission    │ permissions     │ + environment → decision    │
├─────────────────┼─────────────────┼─────────────────────────────┤
│ Простой         │ Средний         │ Сложный, гибкий             │
└─────────────────┴─────────────────┴─────────────────────────────┘
```

---

## RBAC (Role-Based Access Control)

### Базовая реализация

```go
type Permission string

const (
    PermissionReadUsers   Permission = "users:read"
    PermissionWriteUsers  Permission = "users:write"
    PermissionDeleteUsers Permission = "users:delete"
    PermissionReadOrders  Permission = "orders:read"
    PermissionWriteOrders Permission = "orders:write"
    PermissionAdmin       Permission = "admin:*"
)

type Role string

const (
    RoleAdmin   Role = "admin"
    RoleManager Role = "manager"
    RoleUser    Role = "user"
    RoleGuest   Role = "guest"
)

var rolePermissions = map[Role][]Permission{
    RoleAdmin: {
        PermissionAdmin, // Все права
    },
    RoleManager: {
        PermissionReadUsers,
        PermissionWriteUsers,
        PermissionReadOrders,
        PermissionWriteOrders,
    },
    RoleUser: {
        PermissionReadUsers,
        PermissionReadOrders,
    },
    RoleGuest: {
        PermissionReadUsers,
    },
}

func HasPermission(role Role, required Permission) bool {
    permissions, ok := rolePermissions[role]
    if !ok {
        return false
    }

    for _, p := range permissions {
        // Проверка wildcard
        if p == PermissionAdmin {
            return true
        }
        if p == required {
            return true
        }
        // Проверка паттерна (users:* matches users:read)
        if matchPermission(string(p), string(required)) {
            return true
        }
    }
    return false
}

func matchPermission(pattern, permission string) bool {
    if strings.HasSuffix(pattern, ":*") {
        prefix := strings.TrimSuffix(pattern, "*")
        return strings.HasPrefix(permission, prefix)
    }
    return pattern == permission
}
```

### RBAC Middleware

```go
func RequirePermission(permission Permission) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims := GetClaims(r.Context())
            if claims == nil {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }

            if !HasPermission(Role(claims.Role), permission) {
                http.Error(w, "Forbidden", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}

func RequireRole(roles ...Role) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims := GetClaims(r.Context())
            if claims == nil {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }

            userRole := Role(claims.Role)
            for _, role := range roles {
                if userRole == role {
                    next.ServeHTTP(w, r)
                    return
                }
            }

            http.Error(w, "Forbidden", http.StatusForbidden)
        })
    }
}

// Использование
mux.Handle("/admin/users", 
    RequirePermission(PermissionWriteUsers)(adminHandler))

mux.Handle("/admin/settings", 
    RequireRole(RoleAdmin)(settingsHandler))
```

### Иерархия ролей

```go
var roleHierarchy = map[Role][]Role{
    RoleAdmin:   {RoleManager, RoleUser, RoleGuest},
    RoleManager: {RoleUser, RoleGuest},
    RoleUser:    {RoleGuest},
    RoleGuest:   {},
}

func GetEffectiveRoles(role Role) []Role {
    roles := []Role{role}
    if inherited, ok := roleHierarchy[role]; ok {
        roles = append(roles, inherited...)
    }
    return roles
}

func HasPermissionWithHierarchy(role Role, required Permission) bool {
    for _, r := range GetEffectiveRoles(role) {
        if HasPermission(r, required) {
            return true
        }
    }
    return false
}
```

---

## ABAC (Attribute-Based Access Control)

### Policy Engine

```go
type Subject struct {
    ID         string
    Role       string
    Department string
    Level      int
}

type Resource struct {
    Type       string
    Owner      string
    Department string
    Sensitive  bool
}

type Environment struct {
    Time       time.Time
    IP         string
    Location   string
}

type AccessRequest struct {
    Subject     Subject
    Resource    Resource
    Action      string
    Environment Environment
}

type Policy struct {
    Name      string
    Effect    string // "allow" or "deny"
    Condition func(AccessRequest) bool
}

type PolicyEngine struct {
    policies []Policy
}

func (e *PolicyEngine) AddPolicy(p Policy) {
    e.policies = append(e.policies, p)
}

func (e *PolicyEngine) Evaluate(req AccessRequest) bool {
    // Default deny
    allowed := false

    for _, policy := range e.policies {
        if policy.Condition(req) {
            if policy.Effect == "deny" {
                return false // Explicit deny wins
            }
            if policy.Effect == "allow" {
                allowed = true
            }
        }
    }

    return allowed
}
```

### Примеры политик

```go
func InitPolicies() *PolicyEngine {
    engine := &PolicyEngine{}

    // Админы могут всё
    engine.AddPolicy(Policy{
        Name:   "admin-full-access",
        Effect: "allow",
        Condition: func(req AccessRequest) bool {
            return req.Subject.Role == "admin"
        },
    })

    // Пользователи могут читать свои ресурсы
    engine.AddPolicy(Policy{
        Name:   "owner-read",
        Effect: "allow",
        Condition: func(req AccessRequest) bool {
            return req.Action == "read" && req.Resource.Owner == req.Subject.ID
        },
    })

    // Пользователи могут редактировать свои ресурсы
    engine.AddPolicy(Policy{
        Name:   "owner-write",
        Effect: "allow",
        Condition: func(req AccessRequest) bool {
            return req.Action == "write" && req.Resource.Owner == req.Subject.ID
        },
    })

    // Менеджеры могут читать ресурсы своего отдела
    engine.AddPolicy(Policy{
        Name:   "department-manager-read",
        Effect: "allow",
        Condition: func(req AccessRequest) bool {
            return req.Subject.Role == "manager" &&
                req.Action == "read" &&
                req.Resource.Department == req.Subject.Department
        },
    })

    // Запрет доступа к sensitive данным вне рабочего времени
    engine.AddPolicy(Policy{
        Name:   "sensitive-working-hours",
        Effect: "deny",
        Condition: func(req AccessRequest) bool {
            hour := req.Environment.Time.Hour()
            return req.Resource.Sensitive && (hour < 9 || hour > 18)
        },
    })

    // Запрет доступа из неизвестных локаций
    engine.AddPolicy(Policy{
        Name:   "location-restriction",
        Effect: "deny",
        Condition: func(req AccessRequest) bool {
            allowedLocations := []string{"office", "vpn"}
            for _, loc := range allowedLocations {
                if req.Environment.Location == loc {
                    return false
                }
            }
            return req.Resource.Sensitive
        },
    })

    return engine
}
```

### ABAC Middleware

```go
func ABACMiddleware(engine *PolicyEngine, resourceType string, action string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims := GetClaims(r.Context())
            if claims == nil {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }

            // Получаем ресурс (например, из URL или БД)
            resource := getResourceFromRequest(r, resourceType)

            req := AccessRequest{
                Subject: Subject{
                    ID:         claims.UserID,
                    Role:       claims.Role,
                    Department: claims.Department,
                    Level:      claims.Level,
                },
                Resource: resource,
                Action:   action,
                Environment: Environment{
                    Time:     time.Now(),
                    IP:       getClientIP(r),
                    Location: getLocation(r),
                },
            }

            if !engine.Evaluate(req) {
                http.Error(w, "Forbidden", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

---

## Casbin - Policy Engine

```go
import "github.com/casbin/casbin/v2"

// model.conf
/*
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
*/

// policy.csv
/*
p, admin, /admin/*, *
p, manager, /users/*, read
p, manager, /orders/*, *
p, user, /profile, read
p, user, /profile, write

g, alice, admin
g, bob, manager
g, charlie, user
*/

func InitCasbin() (*casbin.Enforcer, error) {
    e, err := casbin.NewEnforcer("model.conf", "policy.csv")
    if err != nil {
        return nil, err
    }
    return e, nil
}

func CasbinMiddleware(e *casbin.Enforcer) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims := GetClaims(r.Context())
            if claims == nil {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }

            // sub = user, obj = path, act = method
            ok, err := e.Enforce(claims.UserID, r.URL.Path, r.Method)
            if err != nil || !ok {
                http.Error(w, "Forbidden", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

### Casbin с БД

```go
import (
    "github.com/casbin/casbin/v2"
    gormadapter "github.com/casbin/gorm-adapter/v3"
)

func InitCasbinWithDB(db *gorm.DB) (*casbin.Enforcer, error) {
    adapter, err := gormadapter.NewAdapterByDB(db)
    if err != nil {
        return nil, err
    }

    e, err := casbin.NewEnforcer("model.conf", adapter)
    if err != nil {
        return nil, err
    }

    // Загружаем политики из БД
    e.LoadPolicy()

    return e, nil
}

// Динамическое управление политиками
func AddPolicy(e *casbin.Enforcer, sub, obj, act string) error {
    _, err := e.AddPolicy(sub, obj, act)
    return err
}

func RemovePolicy(e *casbin.Enforcer, sub, obj, act string) error {
    _, err := e.RemovePolicy(sub, obj, act)
    return err
}

func AddRoleForUser(e *casbin.Enforcer, user, role string) error {
    _, err := e.AddGroupingPolicy(user, role)
    return err
}
```

---

## Resource-Based Authorization

```go
type Document struct {
    ID        string
    OwnerID   string
    TeamID    string
    IsPublic  bool
    Editors   []string
    Viewers   []string
}

func CanAccessDocument(user *User, doc *Document, action string) bool {
    // Владелец может всё
    if doc.OwnerID == user.ID {
        return true
    }

    // Публичные документы можно читать
    if doc.IsPublic && action == "read" {
        return true
    }

    // Проверяем списки доступа
    switch action {
    case "read":
        return contains(doc.Viewers, user.ID) || contains(doc.Editors, user.ID)
    case "write":
        return contains(doc.Editors, user.ID)
    case "delete":
        return false // Только владелец
    }

    return false
}

// Middleware для проверки доступа к ресурсу
func DocumentAccessMiddleware(action string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            user := GetCurrentUser(r.Context())
            docID := chi.URLParam(r, "id")

            doc, err := documentRepo.GetByID(r.Context(), docID)
            if err != nil {
                http.Error(w, "Not found", http.StatusNotFound)
                return
            }

            if !CanAccessDocument(user, doc, action) {
                http.Error(w, "Forbidden", http.StatusForbidden)
                return
            }

            ctx := context.WithValue(r.Context(), "document", doc)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

---

## Scopes (для API)

```go
type Scope string

const (
    ScopeReadProfile  Scope = "read:profile"
    ScopeWriteProfile Scope = "write:profile"
    ScopeReadOrders   Scope = "read:orders"
    ScopeWriteOrders  Scope = "write:orders"
    ScopeAdmin        Scope = "admin"
)

type APIToken struct {
    UserID    string
    Scopes    []Scope
    ExpiresAt time.Time
}

func HasScope(token *APIToken, required Scope) bool {
    for _, s := range token.Scopes {
        if s == ScopeAdmin || s == required {
            return true
        }
    }
    return false
}

func RequireScope(scope Scope) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            token := GetAPIToken(r.Context())
            if token == nil {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }

            if !HasScope(token, scope) {
                http.Error(w, "Insufficient scope", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}

// Использование
mux.Handle("/api/profile", 
    RequireScope(ScopeReadProfile)(profileHandler))
```

---

## Best Practices

### 1. Fail Secure

```go
// ПЛОХО - default allow
func checkAccess(user *User, resource *Resource) bool {
    if user.Role == "blocked" {
        return false
    }
    return true // Всё остальное разрешено
}

// ХОРОШО - default deny
func checkAccess(user *User, resource *Resource) bool {
    if user.Role == "admin" {
        return true
    }
    if resource.OwnerID == user.ID {
        return true
    }
    return false // По умолчанию запрещено
}
```

### 2. Проверка на уровне данных

```go
// ПЛОХО - только проверка роли
func GetOrders(ctx context.Context, userID string) ([]Order, error) {
    return db.Query("SELECT * FROM orders")
}

// ХОРОШО - фильтрация по владельцу
func GetOrders(ctx context.Context, user *User) ([]Order, error) {
    if user.Role == "admin" {
        return db.Query("SELECT * FROM orders")
    }
    return db.Query("SELECT * FROM orders WHERE user_id = ?", user.ID)
}
```

### 3. Аудит

```go
func AuditMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        user := GetCurrentUser(r.Context())
        
        // Логируем попытку доступа
        log.Info("access attempt",
            "user_id", user.ID,
            "method", r.Method,
            "path", r.URL.Path,
            "ip", getClientIP(r),
        )

        wrapped := &responseRecorder{ResponseWriter: w}
        next.ServeHTTP(wrapped, r)

        // Логируем результат
        log.Info("access result",
            "user_id", user.ID,
            "path", r.URL.Path,
            "status", wrapped.status,
        )
    })
}
```

---

## Вопросы на собеседовании

1. **Разница между RBAC и ABAC?**
   - RBAC: права через роли, проще, статичнее
   - ABAC: права через атрибуты, гибче, сложнее
   - RBAC достаточно для большинства случаев

2. **Как реализовать иерархию ролей?**
   - Наследование прав от родительских ролей
   - Или через группы в Casbin

3. **Где проверять авторизацию?**
   - Middleware для общих проверок
   - В сервисном слое для бизнес-логики
   - На уровне запросов к БД для фильтрации

4. **Как обрабатывать отказ в доступе?**
   - 401 Unauthorized - не аутентифицирован
   - 403 Forbidden - нет прав
   - Не раскрывать существование ресурса (404 vs 403)

5. **Что такое principle of least privilege?**
   - Минимальные необходимые права
   - Временные повышения прав
   - Регулярный аудит прав
