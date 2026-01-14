# Error Handling

## Стандартный формат ошибки

```go
type ErrorResponse struct {
    Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
    Code    string            `json:"code"`
    Message string            `json:"message"`
    Details map[string]string `json:"details,omitempty"`
    TraceID string            `json:"trace_id,omitempty"`
}
```

```json
{
    "error": {
        "code": "VALIDATION_ERROR",
        "message": "Invalid input data",
        "details": {
            "email": "invalid email format",
            "age": "must be positive"
        },
        "trace_id": "abc123"
    }
}
```

## Error Codes

```go
const (
    ErrCodeValidation     = "VALIDATION_ERROR"
    ErrCodeNotFound       = "NOT_FOUND"
    ErrCodeConflict       = "CONFLICT"
    ErrCodeUnauthorized   = "UNAUTHORIZED"
    ErrCodeForbidden      = "FORBIDDEN"
    ErrCodeInternal       = "INTERNAL_ERROR"
    ErrCodeRateLimit      = "RATE_LIMIT_EXCEEDED"
    ErrCodeBadRequest     = "BAD_REQUEST"
)
```

## Domain Errors

```go
// Определение
var (
    ErrUserNotFound    = errors.New("user not found")
    ErrUserExists      = errors.New("user already exists")
    ErrInvalidEmail    = errors.New("invalid email")
    ErrInvalidPassword = errors.New("invalid password")
)

// Или с типами
type NotFoundError struct {
    Resource string
    ID       string
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s with id %s not found", e.Resource, e.ID)
}

type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

type ValidationErrors []ValidationError

func (e ValidationErrors) Error() string {
    var msgs []string
    for _, err := range e {
        msgs = append(msgs, err.Error())
    }
    return strings.Join(msgs, "; ")
}
```

## HTTP Error Handler

```go
func respondError(w http.ResponseWriter, err error) {
    var (
        statusCode int
        errCode    string
        message    string
        details    map[string]string
    )
    
    switch {
    case errors.Is(err, ErrUserNotFound):
        statusCode = http.StatusNotFound
        errCode = ErrCodeNotFound
        message = "User not found"
        
    case errors.Is(err, ErrUserExists):
        statusCode = http.StatusConflict
        errCode = ErrCodeConflict
        message = "User already exists"
        
    default:
        // Type assertions
        var notFound *NotFoundError
        var validation ValidationErrors
        
        switch {
        case errors.As(err, &notFound):
            statusCode = http.StatusNotFound
            errCode = ErrCodeNotFound
            message = notFound.Error()
            
        case errors.As(err, &validation):
            statusCode = http.StatusUnprocessableEntity
            errCode = ErrCodeValidation
            message = "Validation failed"
            details = make(map[string]string)
            for _, v := range validation {
                details[v.Field] = v.Message
            }
            
        default:
            statusCode = http.StatusInternalServerError
            errCode = ErrCodeInternal
            message = "Internal server error"
            // Не раскрываем детали внутренних ошибок
            log.Printf("internal error: %v", err)
        }
    }
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(ErrorResponse{
        Error: ErrorDetail{
            Code:    errCode,
            Message: message,
            Details: details,
            TraceID: getTraceID(w),
        },
    })
}
```

## Middleware для Recovery

```go
func RecoveryMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                log.Printf("panic: %v\n%s", err, debug.Stack())
                
                w.Header().Set("Content-Type", "application/json")
                w.WriteHeader(http.StatusInternalServerError)
                json.NewEncoder(w).Encode(ErrorResponse{
                    Error: ErrorDetail{
                        Code:    ErrCodeInternal,
                        Message: "Internal server error",
                    },
                })
            }
        }()
        
        next.ServeHTTP(w, r)
    })
}
```

## gRPC Errors

```go
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    "google.golang.org/genproto/googleapis/rpc/errdetails"
)

func toGRPCError(err error) error {
    switch {
    case errors.Is(err, ErrUserNotFound):
        return status.Error(codes.NotFound, "user not found")
        
    case errors.Is(err, ErrUserExists):
        return status.Error(codes.AlreadyExists, "user already exists")
        
    default:
        var validation ValidationErrors
        if errors.As(err, &validation) {
            st := status.New(codes.InvalidArgument, "validation failed")
            
            var violations []*errdetails.BadRequest_FieldViolation
            for _, v := range validation {
                violations = append(violations, &errdetails.BadRequest_FieldViolation{
                    Field:       v.Field,
                    Description: v.Message,
                })
            }
            
            st, _ = st.WithDetails(&errdetails.BadRequest{
                FieldViolations: violations,
            })
            
            return st.Err()
        }
        
        return status.Error(codes.Internal, "internal error")
    }
}

// Клиент
func handleGRPCError(err error) {
    st, ok := status.FromError(err)
    if !ok {
        log.Printf("unknown error: %v", err)
        return
    }
    
    switch st.Code() {
    case codes.NotFound:
        // handle not found
    case codes.InvalidArgument:
        for _, detail := range st.Details() {
            if badReq, ok := detail.(*errdetails.BadRequest); ok {
                for _, v := range badReq.FieldViolations {
                    log.Printf("field %s: %s", v.Field, v.Description)
                }
            }
        }
    }
}
```

## Problem Details (RFC 7807)

```go
type ProblemDetails struct {
    Type     string `json:"type"`
    Title    string `json:"title"`
    Status   int    `json:"status"`
    Detail   string `json:"detail,omitempty"`
    Instance string `json:"instance,omitempty"`
}
```

```json
{
    "type": "https://api.example.com/errors/validation",
    "title": "Validation Error",
    "status": 422,
    "detail": "The email field is invalid",
    "instance": "/users/123"
}
```

## Senior Tips

1. Не раскрывай внутренние ошибки клиенту
2. Логируй полную ошибку на сервере
3. Включай trace_id для отладки
4. Используй стандартные HTTP статусы
5. Документируй все коды ошибок в OpenAPI
6. Валидационные ошибки — 422, не 400
