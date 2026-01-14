# REST API Design

## Принципы REST

1. **Client-Server** — разделение ответственности
2. **Stateless** — каждый запрос содержит всю информацию
3. **Cacheable** — ответы могут кэшироваться
4. **Uniform Interface** — единообразный интерфейс
5. **Layered System** — клиент не знает о промежуточных слоях

## Именование ресурсов

```
# Существительные, множественное число
GET /users
GET /orders
GET /products

# Иерархия
GET /users/{id}/orders
GET /orders/{id}/items

# ❌ Плохо
GET /getUsers
GET /user/list
POST /createOrder
GET /orders/getById/{id}
```

## HTTP методы

```go
// GET — получение (idempotent, safe)
GET /users         // список
GET /users/{id}    // один ресурс

// POST — создание
POST /users
Body: {"name": "Alice", "email": "alice@example.com"}

// PUT — полная замена (idempotent)
PUT /users/{id}
Body: {"name": "Alice", "email": "new@example.com"}

// PATCH — частичное обновление
PATCH /users/{id}
Body: {"email": "new@example.com"}

// DELETE — удаление (idempotent)
DELETE /users/{id}
```

## Handler в Go

```go
func (h *UserHandler) Routes(r chi.Router) {
    r.Route("/users", func(r chi.Router) {
        r.Get("/", h.List)
        r.Post("/", h.Create)
        r.Route("/{id}", func(r chi.Router) {
            r.Get("/", h.Get)
            r.Put("/", h.Update)
            r.Patch("/", h.PartialUpdate)
            r.Delete("/", h.Delete)
        })
    })
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")
    
    user, err := h.service.GetByID(r.Context(), id)
    if err != nil {
        if errors.Is(err, ErrNotFound) {
            h.respondError(w, http.StatusNotFound, "user not found")
            return
        }
        h.respondError(w, http.StatusInternalServerError, "internal error")
        return
    }
    
    h.respondJSON(w, http.StatusOK, user)
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        h.respondError(w, http.StatusBadRequest, "invalid json")
        return
    }
    
    if err := req.Validate(); err != nil {
        h.respondError(w, http.StatusUnprocessableEntity, err.Error())
        return
    }
    
    user, err := h.service.Create(r.Context(), req)
    if err != nil {
        h.respondError(w, http.StatusInternalServerError, "internal error")
        return
    }
    
    w.Header().Set("Location", fmt.Sprintf("/users/%s", user.ID))
    h.respondJSON(w, http.StatusCreated, user)
}
```

## HTTP статусы

```go
// 2xx Success
http.StatusOK                    // 200 — GET, PUT, PATCH
http.StatusCreated               // 201 — POST (создано)
http.StatusAccepted              // 202 — async операция принята
http.StatusNoContent             // 204 — DELETE (успех, нет тела)

// 4xx Client Error
http.StatusBadRequest            // 400 — неверный формат
http.StatusUnauthorized          // 401 — не аутентифицирован
http.StatusForbidden             // 403 — нет прав
http.StatusNotFound              // 404 — не найдено
http.StatusMethodNotAllowed      // 405 — метод не разрешён
http.StatusConflict              // 409 — конфликт (duplicate)
http.StatusUnprocessableEntity   // 422 — ошибка валидации
http.StatusTooManyRequests       // 429 — rate limit

// 5xx Server Error
http.StatusInternalServerError   // 500 — ошибка сервера
http.StatusBadGateway            // 502 — upstream error
http.StatusServiceUnavailable    // 503 — сервис недоступен
```

## Query Parameters

```go
// Пагинация
GET /users?page=2&per_page=20
GET /users?offset=20&limit=20
GET /users?cursor=eyJpZCI6MTAwfQ&limit=20

// Фильтрация
GET /users?status=active&role=admin
GET /users?created_after=2024-01-01

// Сортировка
GET /users?sort=created_at&order=desc
GET /users?sort=-created_at  // минус = desc

// Поля (sparse fieldsets)
GET /users?fields=id,name,email

// Включение связей
GET /users?include=orders,profile
```

```go
type ListParams struct {
    Page    int    `schema:"page"`
    PerPage int    `schema:"per_page"`
    Sort    string `schema:"sort"`
    Order   string `schema:"order"`
    Status  string `schema:"status"`
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
    var params ListParams
    if err := schema.NewDecoder().Decode(&params, r.URL.Query()); err != nil {
        h.respondError(w, http.StatusBadRequest, "invalid params")
        return
    }
    
    // Defaults
    if params.PerPage == 0 {
        params.PerPage = 20
    }
    if params.PerPage > 100 {
        params.PerPage = 100
    }
    
    users, total, err := h.service.List(r.Context(), params)
    // ...
    
    h.respondJSON(w, http.StatusOK, ListResponse{
        Data: users,
        Meta: Meta{
            Total:   total,
            Page:    params.Page,
            PerPage: params.PerPage,
        },
    })
}
```

## Response Format

```go
// Success
type Response struct {
    Data interface{} `json:"data"`
    Meta *Meta       `json:"meta,omitempty"`
}

type Meta struct {
    Total   int    `json:"total,omitempty"`
    Page    int    `json:"page,omitempty"`
    PerPage int    `json:"per_page,omitempty"`
    Cursor  string `json:"cursor,omitempty"`
}

// Single resource
{
    "data": {
        "id": "123",
        "name": "Alice",
        "email": "alice@example.com"
    }
}

// Collection
{
    "data": [
        {"id": "1", "name": "Alice"},
        {"id": "2", "name": "Bob"}
    ],
    "meta": {
        "total": 100,
        "page": 1,
        "per_page": 20
    }
}
```

## Actions (не CRUD)

```go
// Когда CRUD не подходит — используй POST с действием
POST /orders/{id}/confirm
POST /orders/{id}/cancel
POST /users/{id}/activate
POST /payments/{id}/refund

// Или sub-resource
POST /orders/{id}/confirmation
DELETE /orders/{id}/confirmation  // отмена подтверждения
```

## Middleware

```go
func JSONContentType(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        next.ServeHTTP(w, r)
    })
}

func RequestID(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        id := r.Header.Get("X-Request-ID")
        if id == "" {
            id = uuid.New().String()
        }
        ctx := context.WithValue(r.Context(), requestIDKey, id)
        w.Header().Set("X-Request-ID", id)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func Logger(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
        
        defer func() {
            log.Printf("%s %s %d %s",
                r.Method, r.URL.Path, ww.Status(), time.Since(start))
        }()
        
        next.ServeHTTP(ww, r)
    })
}
```

## Senior Tips

1. Используй существительные, не глаголы
2. Версионируй API: `/api/v1/users`
3. Всегда возвращай JSON (даже ошибки)
4. Используй правильные HTTP статусы
5. Пагинация обязательна для списков
6. Idempotency-Key для POST запросов
7. HATEOAS — опционально, но полезно для discoverability
