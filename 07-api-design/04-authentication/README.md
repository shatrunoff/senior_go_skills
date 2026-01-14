# Authentication

## JWT (JSON Web Token)

### Структура

```
header.payload.signature

eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.
eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4ifQ.
SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c
```

### Генерация токена

```go
import "github.com/golang-jwt/jwt/v5"

type Claims struct {
    UserID string `json:"user_id"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}

func GenerateToken(userID, role string, secret []byte) (string, error) {
    claims := Claims{
        UserID: userID,
        Role:   role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "my-service",
        },
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(secret)
}
```

### Валидация токена

```go
func ValidateToken(tokenString string, secret []byte) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return secret, nil
    })
    
    if err != nil {
        return nil, err
    }
    
    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, errors.New("invalid token")
}
```

### Auth Middleware

```go
func AuthMiddleware(secret []byte) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                http.Error(w, "unauthorized", http.StatusUnauthorized)
                return
            }
            
            // Bearer token
            parts := strings.Split(authHeader, " ")
            if len(parts) != 2 || parts[0] != "Bearer" {
                http.Error(w, "invalid auth header", http.StatusUnauthorized)
                return
            }
            
            claims, err := ValidateToken(parts[1], secret)
            if err != nil {
                http.Error(w, "invalid token", http.StatusUnauthorized)
                return
            }
            
            // Добавляем в context
            ctx := context.WithValue(r.Context(), userClaimsKey, claims)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

// Получение из context
func GetUserClaims(ctx context.Context) *Claims {
    claims, _ := ctx.Value(userClaimsKey).(*Claims)
    return claims
}
```

## API Keys

```go
type APIKeyAuth struct {
    store APIKeyStore
}

func (a *APIKeyAuth) Middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        key := r.Header.Get("X-API-Key")
        if key == "" {
            key = r.URL.Query().Get("api_key")
        }
        
        if key == "" {
            http.Error(w, "api key required", http.StatusUnauthorized)
            return
        }
        
        apiKey, err := a.store.GetByKey(r.Context(), key)
        if err != nil {
            http.Error(w, "invalid api key", http.StatusUnauthorized)
            return
        }
        
        if apiKey.ExpiresAt.Before(time.Now()) {
            http.Error(w, "api key expired", http.StatusUnauthorized)
            return
        }
        
        ctx := context.WithValue(r.Context(), apiKeyContextKey, apiKey)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

## OAuth2

### Authorization Code Flow

```go
import "golang.org/x/oauth2"

var oauth2Config = &oauth2.Config{
    ClientID:     os.Getenv("OAUTH_CLIENT_ID"),
    ClientSecret: os.Getenv("OAUTH_CLIENT_SECRET"),
    RedirectURL:  "http://localhost:8080/callback",
    Scopes:       []string{"openid", "profile", "email"},
    Endpoint: oauth2.Endpoint{
        AuthURL:  "https://provider.com/oauth/authorize",
        TokenURL: "https://provider.com/oauth/token",
    },
}

// Step 1: Redirect to provider
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    state := generateState()
    // Сохранить state в session/cookie
    
    url := oauth2Config.AuthCodeURL(state)
    http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// Step 2: Handle callback
func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
    // Проверить state
    state := r.URL.Query().Get("state")
    if state != expectedState {
        http.Error(w, "invalid state", http.StatusBadRequest)
        return
    }
    
    code := r.URL.Query().Get("code")
    
    // Обменять code на token
    token, err := oauth2Config.Exchange(r.Context(), code)
    if err != nil {
        http.Error(w, "failed to exchange token", http.StatusInternalServerError)
        return
    }
    
    // Получить user info
    client := oauth2Config.Client(r.Context(), token)
    resp, _ := client.Get("https://provider.com/userinfo")
    
    // Создать сессию
    // ...
}
```

## gRPC Authentication

```go
// Interceptor
func AuthInterceptor(secret []byte) grpc.UnaryServerInterceptor {
    return func(
        ctx context.Context,
        req interface{},
        info *grpc.UnaryServerInfo,
        handler grpc.UnaryHandler,
    ) (interface{}, error) {
        // Пропустить публичные методы
        if isPublicMethod(info.FullMethod) {
            return handler(ctx, req)
        }
        
        md, ok := metadata.FromIncomingContext(ctx)
        if !ok {
            return nil, status.Error(codes.Unauthenticated, "missing metadata")
        }
        
        values := md.Get("authorization")
        if len(values) == 0 {
            return nil, status.Error(codes.Unauthenticated, "missing token")
        }
        
        token := strings.TrimPrefix(values[0], "Bearer ")
        claims, err := ValidateToken(token, secret)
        if err != nil {
            return nil, status.Error(codes.Unauthenticated, "invalid token")
        }
        
        ctx = context.WithValue(ctx, userClaimsKey, claims)
        return handler(ctx, req)
    }
}

// Client
func AuthClientInterceptor(token string) grpc.UnaryClientInterceptor {
    return func(
        ctx context.Context,
        method string,
        req, reply interface{},
        cc *grpc.ClientConn,
        invoker grpc.UnaryInvoker,
        opts ...grpc.CallOption,
    ) error {
        ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
        return invoker(ctx, method, req, reply, cc, opts...)
    }
}
```

## Refresh Tokens

```go
type TokenPair struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int    `json:"expires_in"`
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
    var req struct {
        RefreshToken string `json:"refresh_token"`
    }
    json.NewDecoder(r.Body).Decode(&req)
    
    // Валидация refresh token
    claims, err := ValidateRefreshToken(req.RefreshToken)
    if err != nil {
        http.Error(w, "invalid refresh token", http.StatusUnauthorized)
        return
    }
    
    // Проверить что токен не отозван
    if h.tokenStore.IsRevoked(req.RefreshToken) {
        http.Error(w, "token revoked", http.StatusUnauthorized)
        return
    }
    
    // Генерация новой пары
    accessToken, _ := GenerateAccessToken(claims.UserID)
    refreshToken, _ := GenerateRefreshToken(claims.UserID)
    
    // Отозвать старый refresh token
    h.tokenStore.Revoke(req.RefreshToken)
    
    json.NewEncoder(w).Encode(TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    3600,
    })
}
```

## Senior Tips

1. Access token — короткий срок (15 мин - 1 час)
2. Refresh token — длинный срок (дни/недели), храни в БД
3. Храни секреты в env/secrets manager
4. HTTPS обязателен
5. Используй RS256 для микросервисов (публичный ключ для валидации)
6. Rate limit на auth endpoints
