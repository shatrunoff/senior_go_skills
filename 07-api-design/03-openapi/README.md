# OpenAPI (Swagger)

## Спецификация

```yaml
# api/openapi.yaml
openapi: 3.0.3
info:
  title: User API
  version: 1.0.0
  description: API для управления пользователями

servers:
  - url: https://api.example.com/v1
    description: Production
  - url: http://localhost:8080/v1
    description: Development

paths:
  /users:
    get:
      summary: Список пользователей
      operationId: listUsers
      tags:
        - users
      parameters:
        - name: page
          in: query
          schema:
            type: integer
            default: 1
        - name: per_page
          in: query
          schema:
            type: integer
            default: 20
            maximum: 100
        - name: status
          in: query
          schema:
            $ref: '#/components/schemas/UserStatus'
      responses:
        '200':
          description: Список пользователей
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/UserList'
        '401':
          $ref: '#/components/responses/Unauthorized'
    
    post:
      summary: Создать пользователя
      operationId: createUser
      tags:
        - users
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateUserRequest'
      responses:
        '201':
          description: Пользователь создан
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/User'
        '422':
          $ref: '#/components/responses/ValidationError'

  /users/{id}:
    get:
      summary: Получить пользователя
      operationId: getUser
      tags:
        - users
      parameters:
        - $ref: '#/components/parameters/UserId'
      responses:
        '200':
          description: Пользователь
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/User'
        '404':
          $ref: '#/components/responses/NotFound'

components:
  schemas:
    User:
      type: object
      required:
        - id
        - email
        - name
      properties:
        id:
          type: string
          format: uuid
        email:
          type: string
          format: email
        name:
          type: string
        status:
          $ref: '#/components/schemas/UserStatus'
        created_at:
          type: string
          format: date-time
    
    UserStatus:
      type: string
      enum:
        - active
        - inactive
        - banned
    
    CreateUserRequest:
      type: object
      required:
        - email
        - name
      properties:
        email:
          type: string
          format: email
        name:
          type: string
          minLength: 1
          maxLength: 100
    
    UserList:
      type: object
      properties:
        data:
          type: array
          items:
            $ref: '#/components/schemas/User'
        meta:
          $ref: '#/components/schemas/PaginationMeta'
    
    PaginationMeta:
      type: object
      properties:
        total:
          type: integer
        page:
          type: integer
        per_page:
          type: integer
    
    Error:
      type: object
      properties:
        error:
          type: object
          properties:
            code:
              type: string
            message:
              type: string
            details:
              type: object
              additionalProperties:
                type: string

  parameters:
    UserId:
      name: id
      in: path
      required: true
      schema:
        type: string
        format: uuid

  responses:
    NotFound:
      description: Ресурс не найден
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
    
    Unauthorized:
      description: Не авторизован
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'
    
    ValidationError:
      description: Ошибка валидации
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/Error'

  securitySchemes:
    bearerAuth:
      type: http
      scheme: bearer
      bearerFormat: JWT

security:
  - bearerAuth: []
```

## Генерация кода

### oapi-codegen

```bash
go install github.com/deepmap/oapi-codegen/v2/cmd/oapi-codegen@latest

# Генерация типов
oapi-codegen -generate types -package api api/openapi.yaml > api/types.gen.go

# Генерация сервера (chi)
oapi-codegen -generate chi-server -package api api/openapi.yaml > api/server.gen.go

# Генерация клиента
oapi-codegen -generate client -package api api/openapi.yaml > api/client.gen.go
```

### Конфиг файл

```yaml
# oapi-codegen.yaml
package: api
output: api/api.gen.go
generate:
  - types
  - chi-server
  - client
```

```bash
oapi-codegen --config oapi-codegen.yaml api/openapi.yaml
```

## Реализация сервера

```go
// Сгенерированный интерфейс
type ServerInterface interface {
    ListUsers(w http.ResponseWriter, r *http.Request, params ListUsersParams)
    CreateUser(w http.ResponseWriter, r *http.Request)
    GetUser(w http.ResponseWriter, r *http.Request, id string)
}

// Реализация
type Server struct {
    service *UserService
}

func (s *Server) ListUsers(w http.ResponseWriter, r *http.Request, params ListUsersParams) {
    page := 1
    if params.Page != nil {
        page = *params.Page
    }
    
    users, total, err := s.service.List(r.Context(), page, params.PerPage)
    if err != nil {
        respondError(w, http.StatusInternalServerError, err)
        return
    }
    
    respondJSON(w, http.StatusOK, UserList{
        Data: users,
        Meta: &PaginationMeta{Total: &total, Page: &page},
    })
}

func (s *Server) CreateUser(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, err)
        return
    }
    
    user, err := s.service.Create(r.Context(), req.Email, req.Name)
    if err != nil {
        respondError(w, http.StatusInternalServerError, err)
        return
    }
    
    respondJSON(w, http.StatusCreated, user)
}

// Подключение
func main() {
    server := &Server{service: userService}
    
    r := chi.NewRouter()
    HandlerFromMux(server, r)
    
    http.ListenAndServe(":8080", r)
}
```

## Swagger UI

```go
import (
    "github.com/swaggo/http-swagger"
)

func main() {
    r := chi.NewRouter()
    
    // API routes
    r.Mount("/api/v1", apiRouter)
    
    // Swagger UI
    r.Get("/swagger/*", httpSwagger.Handler(
        httpSwagger.URL("/api/openapi.yaml"),
    ))
    
    // Serve spec
    r.Get("/api/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
        http.ServeFile(w, r, "api/openapi.yaml")
    })
}
```

## Валидация запросов

```go
import "github.com/getkin/kin-openapi/openapi3filter"

func ValidateRequest(spec *openapi3.T) func(http.Handler) http.Handler {
    router, _ := gorillamux.NewRouter(spec)
    
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            route, pathParams, _ := router.FindRoute(r)
            
            input := &openapi3filter.RequestValidationInput{
                Request:    r,
                PathParams: pathParams,
                Route:      route,
            }
            
            if err := openapi3filter.ValidateRequest(r.Context(), input); err != nil {
                respondError(w, http.StatusBadRequest, err)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}
```

## Senior Tips

1. OpenAPI spec — source of truth
2. Генерируй код из спеки, не наоборот
3. Версионируй спецификацию вместе с кодом
4. Используй `$ref` для переиспользования схем
5. Swagger UI для документации и тестирования
6. Валидируй запросы по спеке в middleware
