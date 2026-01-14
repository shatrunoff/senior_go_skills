# Authentication в Go

## Методы аутентификации

```
┌────────────────────────────────────────────────────────────────┐
│                   AUTHENTICATION METHODS                        │
├────────────────┬───────────────┬───────────────┬───────────────┤
│   Password     │     Token     │  Certificate  │   External    │
├────────────────┼───────────────┼───────────────┼───────────────┤
│ • Basic Auth   │ • JWT         │ • mTLS        │ • OAuth2      │
│ • Form login   │ • API Key     │ • Client cert │ • OIDC        │
│ • Session      │ • Bearer      │               │ • SAML        │
└────────────────┴───────────────┴───────────────┴───────────────┘
```

---

## Хеширование паролей

### bcrypt (рекомендуется)

```go
import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
    // Cost 10-12 для production (баланс безопасности и скорости)
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(bytes), err
}

func CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

### argon2 (современная альтернатива)

```go
import "golang.org/x/crypto/argon2"

type Argon2Params struct {
    Memory      uint32
    Iterations  uint32
    Parallelism uint8
    SaltLength  uint32
    KeyLength   uint32
}

var DefaultParams = Argon2Params{
    Memory:      64 * 1024, // 64 MB
    Iterations:  3,
    Parallelism: 2,
    SaltLength:  16,
    KeyLength:   32,
}

func HashPasswordArgon2(password string) (string, error) {
    salt := make([]byte, DefaultParams.SaltLength)
    if _, err := rand.Read(salt); err != nil {
        return "", err
    }

    hash := argon2.IDKey(
        []byte(password),
        salt,
        DefaultParams.Iterations,
        DefaultParams.Memory,
        DefaultParams.Parallelism,
        DefaultParams.KeyLength,
    )

    // Формат: $argon2id$v=19$m=65536,t=3,p=2$<salt>$<hash>
    b64Salt := base64.RawStdEncoding.EncodeToString(salt)
    b64Hash := base64.RawStdEncoding.EncodeToString(hash)

    return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
        argon2.Version, DefaultParams.Memory, DefaultParams.Iterations,
        DefaultParams.Parallelism, b64Salt, b64Hash), nil
}
```

### Сравнение алгоритмов

| Алгоритм | Плюсы | Минусы |
|----------|-------|--------|
| bcrypt | Проверенный, широко используется | Ограничен 72 байтами |
| argon2id | Современный, memory-hard | Сложнее настроить |
| scrypt | Memory-hard | Менее популярен |
| PBKDF2 | Простой, FIPS-совместимый | Менее устойчив к GPU |

**НИКОГДА не используйте:** MD5, SHA1, SHA256 без salt для паролей!

---

## JWT (JSON Web Tokens)

### Структура JWT

```
Header.Payload.Signature

eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.    <- Header (base64)
eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6Ikp.. <- Payload (base64)
SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c <- Signature
```

### Реализация с golang-jwt

```go
import "github.com/golang-jwt/jwt/v5"

var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

type Claims struct {
    UserID string `json:"user_id"`
    Email  string `json:"email"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}

func GenerateToken(userID, email, role string) (string, error) {
    claims := Claims{
        UserID: userID,
        Email:  email,
        Role:   role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            NotBefore: jwt.NewNumericDate(time.Now()),
            Issuer:    "my-service",
            Subject:   userID,
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}

func ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
        // Проверяем алгоритм
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return jwtSecret, nil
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

### JWT с RSA (для микросервисов)

```go
var (
    privateKey *rsa.PrivateKey
    publicKey  *rsa.PublicKey
)

func init() {
    // Загрузка приватного ключа (только auth service)
    privPEM, _ := os.ReadFile("private.pem")
    block, _ := pem.Decode(privPEM)
    privateKey, _ = x509.ParsePKCS1PrivateKey(block.Bytes)

    // Публичный ключ (все сервисы)
    pubPEM, _ := os.ReadFile("public.pem")
    block, _ = pem.Decode(pubPEM)
    pub, _ := x509.ParsePKIXPublicKey(block.Bytes)
    publicKey = pub.(*rsa.PublicKey)
}

func GenerateTokenRSA(claims *Claims) (string, error) {
    token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
    return token.SignedString(privateKey)
}

func ValidateTokenRSA(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (any, error) {
        if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
            return nil, fmt.Errorf("unexpected signing method")
        }
        return publicKey, nil
    })
    // ...
}
```

### JWT Middleware

```go
func JWTMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Authorization header required", http.StatusUnauthorized)
            return
        }

        // Bearer <token>
        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
            return
        }

        claims, err := ValidateToken(parts[1])
        if err != nil {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        // Добавляем claims в context
        ctx := context.WithValue(r.Context(), "claims", claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Получение claims из context
func GetClaims(ctx context.Context) *Claims {
    claims, _ := ctx.Value("claims").(*Claims)
    return claims
}
```

### Refresh Tokens

```go
type TokenPair struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int64  `json:"expires_in"`
}

func GenerateTokenPair(userID string) (*TokenPair, error) {
    // Access token - короткоживущий (15 мин)
    accessClaims := Claims{
        UserID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
        },
    }
    accessToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(jwtSecret)

    // Refresh token - долгоживущий (7 дней), хранится в БД
    refreshToken := generateSecureToken(32)
    
    // Сохраняем refresh token в БД
    err := saveRefreshToken(userID, refreshToken, time.Now().Add(7*24*time.Hour))
    if err != nil {
        return nil, err
    }

    return &TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    900, // 15 минут в секундах
    }, nil
}

func RefreshTokens(refreshToken string) (*TokenPair, error) {
    // Проверяем refresh token в БД
    userID, err := validateRefreshToken(refreshToken)
    if err != nil {
        return nil, err
    }

    // Удаляем старый refresh token (rotation)
    deleteRefreshToken(refreshToken)

    // Генерируем новую пару
    return GenerateTokenPair(userID)
}

func generateSecureToken(length int) string {
    b := make([]byte, length)
    rand.Read(b)
    return base64.URLEncoding.EncodeToString(b)
}
```

---

## OAuth2 / OIDC

### OAuth2 Client

```go
import "golang.org/x/oauth2"
import "golang.org/x/oauth2/google"

var oauth2Config = &oauth2.Config{
    ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
    ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
    RedirectURL:  "http://localhost:8080/callback",
    Scopes:       []string{"openid", "profile", "email"},
    Endpoint:     google.Endpoint,
}

// Шаг 1: Редирект на провайдера
func handleLogin(w http.ResponseWriter, r *http.Request) {
    state := generateSecureToken(16)
    // Сохраняем state в cookie/session для проверки
    http.SetCookie(w, &http.Cookie{
        Name:     "oauth_state",
        Value:    state,
        HttpOnly: true,
        Secure:   true,
        SameSite: http.SameSiteLaxMode,
    })

    url := oauth2Config.AuthCodeURL(state)
    http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// Шаг 2: Callback от провайдера
func handleCallback(w http.ResponseWriter, r *http.Request) {
    // Проверяем state
    stateCookie, _ := r.Cookie("oauth_state")
    if r.URL.Query().Get("state") != stateCookie.Value {
        http.Error(w, "Invalid state", http.StatusBadRequest)
        return
    }

    // Обмениваем code на token
    code := r.URL.Query().Get("code")
    token, err := oauth2Config.Exchange(r.Context(), code)
    if err != nil {
        http.Error(w, "Failed to exchange token", http.StatusInternalServerError)
        return
    }

    // Получаем информацию о пользователе
    client := oauth2Config.Client(r.Context(), token)
    resp, _ := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
    defer resp.Body.Close()

    var userInfo struct {
        ID    string `json:"id"`
        Email string `json:"email"`
        Name  string `json:"name"`
    }
    json.NewDecoder(resp.Body).Decode(&userInfo)

    // Создаём/обновляем пользователя в БД
    // Генерируем свой JWT
    // ...
}
```

### OIDC (OpenID Connect)

```go
import "github.com/coreos/go-oidc/v3/oidc"

var (
    oidcProvider *oidc.Provider
    oidcVerifier *oidc.IDTokenVerifier
)

func initOIDC(ctx context.Context) error {
    provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
    if err != nil {
        return err
    }
    oidcProvider = provider
    oidcVerifier = provider.Verifier(&oidc.Config{
        ClientID: os.Getenv("GOOGLE_CLIENT_ID"),
    })
    return nil
}

func handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
    // ... exchange code for token ...

    // Верифицируем ID token
    rawIDToken, ok := token.Extra("id_token").(string)
    if !ok {
        http.Error(w, "No id_token", http.StatusInternalServerError)
        return
    }

    idToken, err := oidcVerifier.Verify(r.Context(), rawIDToken)
    if err != nil {
        http.Error(w, "Invalid id_token", http.StatusUnauthorized)
        return
    }

    var claims struct {
        Email         string `json:"email"`
        EmailVerified bool   `json:"email_verified"`
        Name          string `json:"name"`
    }
    idToken.Claims(&claims)

    // Используем claims
}
```

---

## Session-based Authentication

```go
import "github.com/gorilla/sessions"

var store = sessions.NewCookieStore([]byte(os.Getenv("SESSION_SECRET")))

func init() {
    store.Options = &sessions.Options{
        Path:     "/",
        MaxAge:   86400 * 7, // 7 дней
        HttpOnly: true,
        Secure:   true,
        SameSite: http.SameSiteStrictMode,
    }
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
    // Проверяем credentials
    user, err := authenticateUser(r.FormValue("email"), r.FormValue("password"))
    if err != nil {
        http.Error(w, "Invalid credentials", http.StatusUnauthorized)
        return
    }

    // Создаём сессию
    session, _ := store.Get(r, "session")
    session.Values["user_id"] = user.ID
    session.Values["authenticated"] = true
    session.Save(r, w)

    http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
    session, _ := store.Get(r, "session")
    session.Values["authenticated"] = false
    session.Options.MaxAge = -1 // Удаляем cookie
    session.Save(r, w)

    http.Redirect(w, r, "/", http.StatusSeeOther)
}

func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        session, _ := store.Get(r, "session")
        
        if auth, ok := session.Values["authenticated"].(bool); !ok || !auth {
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

### Redis Session Store

```go
import "github.com/rbcervilla/redisstore/v9"

func initRedisStore() *redisstore.RedisStore {
    client := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })

    store, _ := redisstore.NewRedisStore(context.Background(), client)
    store.KeyPrefix("session:")
    store.Options(sessions.Options{
        Path:     "/",
        MaxAge:   86400 * 7,
        HttpOnly: true,
        Secure:   true,
    })

    return store
}
```

---

## API Keys

```go
type APIKey struct {
    ID        string
    Key       string // Хешированный
    Name      string
    UserID    string
    Scopes    []string
    ExpiresAt time.Time
    CreatedAt time.Time
}

func GenerateAPIKey() (plainKey string, hashedKey string, err error) {
    // Генерируем случайный ключ
    keyBytes := make([]byte, 32)
    if _, err := rand.Read(keyBytes); err != nil {
        return "", "", err
    }
    
    plainKey = base64.URLEncoding.EncodeToString(keyBytes)
    
    // Хешируем для хранения (SHA256 достаточно для API keys)
    hash := sha256.Sum256([]byte(plainKey))
    hashedKey = hex.EncodeToString(hash[:])
    
    return plainKey, hashedKey, nil
}

func ValidateAPIKey(key string) (*APIKey, error) {
    hash := sha256.Sum256([]byte(key))
    hashedKey := hex.EncodeToString(hash[:])
    
    apiKey, err := db.GetAPIKeyByHash(hashedKey)
    if err != nil {
        return nil, errors.New("invalid API key")
    }
    
    if time.Now().After(apiKey.ExpiresAt) {
        return nil, errors.New("API key expired")
    }
    
    return apiKey, nil
}

func APIKeyMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        key := r.Header.Get("X-API-Key")
        if key == "" {
            key = r.URL.Query().Get("api_key")
        }
        
        if key == "" {
            http.Error(w, "API key required", http.StatusUnauthorized)
            return
        }
        
        apiKey, err := ValidateAPIKey(key)
        if err != nil {
            http.Error(w, err.Error(), http.StatusUnauthorized)
            return
        }
        
        ctx := context.WithValue(r.Context(), "api_key", apiKey)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

---

## Multi-Factor Authentication (MFA)

### TOTP (Time-based One-Time Password)

```go
import "github.com/pquerna/otp/totp"

func GenerateTOTPSecret(email string) (string, string, error) {
    key, err := totp.Generate(totp.GenerateOpts{
        Issuer:      "MyApp",
        AccountName: email,
    })
    if err != nil {
        return "", "", err
    }
    
    // secret - сохраняем в БД (зашифрованным!)
    // URL - для QR кода
    return key.Secret(), key.URL(), nil
}

func ValidateTOTP(secret, code string) bool {
    return totp.Validate(code, secret)
}

// Handler для включения MFA
func handleEnableMFA(w http.ResponseWriter, r *http.Request) {
    user := GetCurrentUser(r.Context())
    
    secret, url, _ := GenerateTOTPSecret(user.Email)
    
    // Временно сохраняем secret (до подтверждения)
    cache.Set("mfa_setup:"+user.ID, secret, 10*time.Minute)
    
    // Возвращаем URL для QR кода
    json.NewEncoder(w).Encode(map[string]string{
        "qr_url": url,
    })
}

// Handler для подтверждения MFA
func handleVerifyMFA(w http.ResponseWriter, r *http.Request) {
    user := GetCurrentUser(r.Context())
    code := r.FormValue("code")
    
    secret, _ := cache.Get("mfa_setup:" + user.ID)
    
    if !ValidateTOTP(secret, code) {
        http.Error(w, "Invalid code", http.StatusBadRequest)
        return
    }
    
    // Сохраняем secret в БД (зашифрованным)
    user.MFASecret = encrypt(secret)
    user.MFAEnabled = true
    db.Save(user)
    
    cache.Delete("mfa_setup:" + user.ID)
    
    w.WriteHeader(http.StatusOK)
}
```

---

## JWT vs Sessions

| Аспект | JWT | Sessions |
|--------|-----|----------|
| Хранение | Клиент (localStorage/cookie) | Сервер (Redis/DB) |
| Stateless | Да | Нет |
| Масштабирование | Легко | Требует shared storage |
| Отзыв токена | Сложно | Легко |
| Размер | Больше | Меньше (только ID) |
| Микросервисы | Хорошо подходит | Сложнее |

### Когда что использовать

**JWT:**
- Микросервисная архитектура
- API для мобильных приложений
- Stateless требования
- Короткоживущие токены

**Sessions:**
- Традиционные веб-приложения
- Нужен быстрый отзыв доступа
- Чувствительные данные
- Простота реализации

---

## Вопросы на собеседовании

1. **Почему нельзя использовать MD5/SHA256 для паролей?**
   - Слишком быстрые (GPU атаки)
   - Нет salt по умолчанию
   - Нужны специализированные алгоритмы (bcrypt, argon2)

2. **Как безопасно хранить JWT secret?**
   - Environment variables
   - Secrets manager (Vault, AWS Secrets Manager)
   - Никогда в коде или git

3. **Что делать если JWT украден?**
   - Короткий срок жизни access token
   - Blacklist для отозванных токенов
   - Refresh token rotation
   - Привязка к IP/fingerprint

4. **Разница между OAuth2 и OIDC?**
   - OAuth2 - авторизация (доступ к ресурсам)
   - OIDC - аутентификация (identity) поверх OAuth2
   - OIDC добавляет ID token с информацией о пользователе

5. **Как защитить refresh token?**
   - HttpOnly cookie
   - Rotation при каждом использовании
   - Хранение в БД с возможностью отзыва
   - Привязка к device/session
