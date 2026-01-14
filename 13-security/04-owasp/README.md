# OWASP Top 10 и защита в Go

## OWASP Top 10 (2021)

| # | Уязвимость | Описание |
|---|------------|----------|
| A01 | Broken Access Control | Нарушение контроля доступа |
| A02 | Cryptographic Failures | Криптографические ошибки |
| A03 | Injection | SQL, NoSQL, OS, LDAP injection |
| A04 | Insecure Design | Небезопасный дизайн |
| A05 | Security Misconfiguration | Неправильная конфигурация |
| A06 | Vulnerable Components | Уязвимые компоненты |
| A07 | Auth Failures | Ошибки аутентификации |
| A08 | Software Integrity Failures | Нарушение целостности |
| A09 | Logging Failures | Недостаточное логирование |
| A10 | SSRF | Server-Side Request Forgery |

---

## A01: Broken Access Control

### Проблема

```go
// ПЛОХО - нет проверки владельца
func GetOrder(w http.ResponseWriter, r *http.Request) {
    orderID := r.URL.Query().Get("id")
    order, _ := db.GetOrder(orderID) // Любой может получить любой заказ!
    json.NewEncoder(w).Encode(order)
}
```

### Решение

```go
// ХОРОШО - проверка владельца
func GetOrder(w http.ResponseWriter, r *http.Request) {
    user := GetCurrentUser(r.Context())
    orderID := r.URL.Query().Get("id")
    
    order, err := db.GetOrder(orderID)
    if err != nil {
        http.Error(w, "Not found", http.StatusNotFound)
        return
    }
    
    // Проверяем права доступа
    if order.UserID != user.ID && user.Role != "admin" {
        http.Error(w, "Forbidden", http.StatusForbidden)
        return
    }
    
    json.NewEncoder(w).Encode(order)
}
```

### IDOR (Insecure Direct Object Reference)

```go
// ПЛОХО - предсказуемые ID
// /api/users/1, /api/users/2, /api/users/3

// ХОРОШО - UUID
// /api/users/550e8400-e29b-41d4-a716-446655440000

// Или проверка на уровне запроса
func GetUserOrders(ctx context.Context, userID string) ([]Order, error) {
    currentUser := GetCurrentUser(ctx)
    
    // Пользователь может видеть только свои заказы
    if currentUser.ID != userID && currentUser.Role != "admin" {
        return nil, ErrForbidden
    }
    
    return db.Query("SELECT * FROM orders WHERE user_id = ?", userID)
}
```

---

## A03: Injection

### SQL Injection

```go
// ПЛОХО - конкатенация строк
func GetUser(username string) (*User, error) {
    query := "SELECT * FROM users WHERE username = '" + username + "'"
    // username = "admin'--" → SELECT * FROM users WHERE username = 'admin'--'
    return db.Query(query)
}

// ХОРОШО - параметризованные запросы
func GetUser(username string) (*User, error) {
    query := "SELECT * FROM users WHERE username = $1"
    return db.QueryRow(query, username).Scan(...)
}

// ХОРОШО - с sqlx
func GetUser(username string) (*User, error) {
    var user User
    err := db.Get(&user, "SELECT * FROM users WHERE username = $1", username)
    return &user, err
}
```

### NoSQL Injection (MongoDB)

```go
// ПЛОХО
filter := bson.M{"username": username, "password": password}
// password = {"$ne": ""} → обходит проверку пароля

// ХОРОШО - явная типизация
filter := bson.M{
    "username": bson.M{"$eq": username},
    "password": bson.M{"$eq": hashedPassword},
}
```

### Command Injection

```go
// ПЛОХО
func Ping(host string) (string, error) {
    cmd := exec.Command("sh", "-c", "ping -c 1 "+host)
    // host = "google.com; rm -rf /" → катастрофа!
    return cmd.Output()
}

// ХОРОШО - без shell
func Ping(host string) (string, error) {
    // Валидация
    if !isValidHostname(host) {
        return "", errors.New("invalid hostname")
    }
    
    cmd := exec.Command("ping", "-c", "1", host)
    return cmd.Output()
}

func isValidHostname(host string) bool {
    // Только буквы, цифры, точки и дефисы
    matched, _ := regexp.MatchString(`^[a-zA-Z0-9][a-zA-Z0-9\.\-]*$`, host)
    return matched && len(host) <= 253
}
```

### Template Injection

```go
// ПЛОХО - пользовательский ввод в шаблоне
func Handler(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    tmpl := template.Must(template.New("").Parse("<h1>Hello " + name + "</h1>"))
    tmpl.Execute(w, nil)
}

// ХОРОШО - данные через контекст
func Handler(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    tmpl := template.Must(template.New("").Parse("<h1>Hello {{.Name}}</h1>"))
    tmpl.Execute(w, map[string]string{"Name": name})
    // html/template автоматически экранирует
}
```

---

## A02: Cryptographic Failures

### Хранение паролей

```go
// ПЛОХО
hash := md5.Sum([]byte(password))
hash := sha256.Sum256([]byte(password))

// ХОРОШО
hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
```

### Генерация случайных значений

```go
// ПЛОХО - предсказуемый генератор
import "math/rand"
token := rand.Int63()

// ХОРОШО - криптографически стойкий
import "crypto/rand"
b := make([]byte, 32)
rand.Read(b)
token := base64.URLEncoding.EncodeToString(b)
```

### Шифрование данных

```go
// AES-GCM (authenticated encryption)
func Encrypt(plaintext, key []byte) ([]byte, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return nil, err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return nil, err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err := rand.Read(nonce); err != nil {
        return nil, err
    }

    return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func Decrypt(ciphertext, key []byte) ([]byte, error) {
    block, err := aes.NewCipher(key)
    if err != nil {
        return nil, err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return nil, err
    }

    nonceSize := gcm.NonceSize()
    if len(ciphertext) < nonceSize {
        return nil, errors.New("ciphertext too short")
    }

    nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
    return gcm.Open(nil, nonce, ciphertext, nil)
}
```

---

## A05: Security Misconfiguration

### CORS

```go
func CORSMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        origin := r.Header.Get("Origin")
        
        // ПЛОХО
        // w.Header().Set("Access-Control-Allow-Origin", "*")
        
        // ХОРОШО - whitelist
        allowedOrigins := map[string]bool{
            "https://example.com":     true,
            "https://app.example.com": true,
        }
        
        if allowedOrigins[origin] {
            w.Header().Set("Access-Control-Allow-Origin", origin)
            w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
            w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
            w.Header().Set("Access-Control-Allow-Credentials", "true")
        }
        
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}
```

### Security Headers

```go
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Защита от clickjacking
        w.Header().Set("X-Frame-Options", "DENY")
        
        // Защита от XSS
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        
        // Content Security Policy
        w.Header().Set("Content-Security-Policy", 
            "default-src 'self'; script-src 'self'; style-src 'self'")
        
        // HTTPS only
        w.Header().Set("Strict-Transport-Security", 
            "max-age=31536000; includeSubDomains")
        
        // Referrer Policy
        w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
        
        next.ServeHTTP(w, r)
    })
}
```

### Отключение debug в production

```go
func main() {
    if os.Getenv("ENV") == "production" {
        gin.SetMode(gin.ReleaseMode)
    }
    
    // Не показывать stack traces пользователям
    if os.Getenv("ENV") == "production" {
        defer func() {
            if r := recover(); r != nil {
                log.Printf("Panic: %v\n%s", r, debug.Stack())
                http.Error(w, "Internal Server Error", 500)
            }
        }()
    }
}
```

---

## A07: Authentication Failures

### Rate Limiting

```go
import "golang.org/x/time/rate"

type RateLimiter struct {
    limiters map[string]*rate.Limiter
    mu       sync.RWMutex
}

func (rl *RateLimiter) GetLimiter(key string) *rate.Limiter {
    rl.mu.Lock()
    defer rl.mu.Unlock()
    
    if limiter, exists := rl.limiters[key]; exists {
        return limiter
    }
    
    // 5 запросов в секунду, burst 10
    limiter := rate.NewLimiter(5, 10)
    rl.limiters[key] = limiter
    return limiter
}

func RateLimitMiddleware(rl *RateLimiter) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ip := getClientIP(r)
            limiter := rl.GetLimiter(ip)
            
            if !limiter.Allow() {
                http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
                return
            }
            
            next.ServeHTTP(w, r)
        })
    }
}
```

### Brute Force Protection

```go
type LoginAttempts struct {
    attempts map[string]*attemptInfo
    mu       sync.RWMutex
}

type attemptInfo struct {
    count     int
    blockedAt time.Time
}

func (la *LoginAttempts) RecordFailure(username string) {
    la.mu.Lock()
    defer la.mu.Unlock()
    
    info, exists := la.attempts[username]
    if !exists {
        info = &attemptInfo{}
        la.attempts[username] = info
    }
    
    info.count++
    
    // Блокировка после 5 неудачных попыток
    if info.count >= 5 {
        info.blockedAt = time.Now()
    }
}

func (la *LoginAttempts) IsBlocked(username string) bool {
    la.mu.RLock()
    defer la.mu.RUnlock()
    
    info, exists := la.attempts[username]
    if !exists {
        return false
    }
    
    // Блокировка на 15 минут
    if !info.blockedAt.IsZero() && time.Since(info.blockedAt) < 15*time.Minute {
        return true
    }
    
    return false
}

func (la *LoginAttempts) Reset(username string) {
    la.mu.Lock()
    defer la.mu.Unlock()
    delete(la.attempts, username)
}
```

---

## A10: SSRF (Server-Side Request Forgery)

```go
// ПЛОХО - пользователь контролирует URL
func FetchURL(w http.ResponseWriter, r *http.Request) {
    url := r.URL.Query().Get("url")
    resp, _ := http.Get(url) // Может обратиться к internal сервисам!
    io.Copy(w, resp.Body)
}

// ХОРОШО - валидация и whitelist
func FetchURL(w http.ResponseWriter, r *http.Request) {
    urlStr := r.URL.Query().Get("url")
    
    parsedURL, err := url.Parse(urlStr)
    if err != nil {
        http.Error(w, "Invalid URL", http.StatusBadRequest)
        return
    }
    
    // Проверяем схему
    if parsedURL.Scheme != "https" {
        http.Error(w, "Only HTTPS allowed", http.StatusBadRequest)
        return
    }
    
    // Проверяем хост
    allowedHosts := map[string]bool{
        "api.example.com": true,
        "cdn.example.com": true,
    }
    if !allowedHosts[parsedURL.Host] {
        http.Error(w, "Host not allowed", http.StatusBadRequest)
        return
    }
    
    // Проверяем, что это не internal IP
    if isInternalIP(parsedURL.Host) {
        http.Error(w, "Internal IPs not allowed", http.StatusBadRequest)
        return
    }
    
    resp, err := http.Get(urlStr)
    // ...
}

func isInternalIP(host string) bool {
    ips, err := net.LookupIP(host)
    if err != nil {
        return true // При ошибке считаем опасным
    }
    
    for _, ip := range ips {
        if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
            return true
        }
    }
    return false
}
```

---

## XSS (Cross-Site Scripting)

### Защита в шаблонах

```go
import "html/template"

// html/template автоматически экранирует
tmpl := template.Must(template.New("").Parse(`
    <h1>{{.Title}}</h1>
    <p>{{.Content}}</p>
`))

// Для JSON в HTML
tmpl := template.Must(template.New("").Parse(`
    <script>
        var data = {{.Data}};
    </script>
`))
// .Data должен быть template.JS для безопасной вставки
```

### Санитизация HTML

```go
import "github.com/microcosm-cc/bluemonday"

func SanitizeHTML(input string) string {
    p := bluemonday.UGCPolicy() // User Generated Content policy
    return p.Sanitize(input)
}

// Строгая политика - только текст
func StrictSanitize(input string) string {
    p := bluemonday.StrictPolicy()
    return p.Sanitize(input)
}
```

---

## CSRF (Cross-Site Request Forgery)

```go
import "github.com/gorilla/csrf"

func main() {
    // 32-byte ключ
    csrfKey := []byte(os.Getenv("CSRF_KEY"))
    
    csrfMiddleware := csrf.Protect(
        csrfKey,
        csrf.Secure(true),                    // Только HTTPS
        csrf.HttpOnly(true),                  // HttpOnly cookie
        csrf.SameSite(csrf.SameSiteStrictMode),
    )
    
    mux := http.NewServeMux()
    mux.HandleFunc("/form", formHandler)
    
    http.ListenAndServe(":8080", csrfMiddleware(mux))
}

func formHandler(w http.ResponseWriter, r *http.Request) {
    // Получаем токен для формы
    token := csrf.Token(r)
    
    tmpl.Execute(w, map[string]string{
        "CSRFToken": token,
    })
}

// В шаблоне
// <input type="hidden" name="gorilla.csrf.Token" value="{{.CSRFToken}}">
```

---

## Input Validation

```go
import "github.com/go-playground/validator/v10"

type CreateUserRequest struct {
    Email    string `json:"email" validate:"required,email,max=255"`
    Password string `json:"password" validate:"required,min=8,max=72"`
    Name     string `json:"name" validate:"required,min=1,max=100"`
    Age      int    `json:"age" validate:"omitempty,min=0,max=150"`
}

var validate = validator.New()

func CreateUser(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }
    
    if err := validate.Struct(req); err != nil {
        errors := err.(validator.ValidationErrors)
        http.Error(w, formatValidationErrors(errors), http.StatusBadRequest)
        return
    }
    
    // Дополнительная санитизация
    req.Name = strings.TrimSpace(req.Name)
    req.Email = strings.ToLower(strings.TrimSpace(req.Email))
    
    // Создаём пользователя
}
```

---

## Вопросы на собеседовании

1. **Как защититься от SQL injection?**
   - Параметризованные запросы
   - ORM с prepared statements
   - Никогда не конкатенировать пользовательский ввод

2. **Что такое XSS и как защититься?**
   - Выполнение скриптов в браузере жертвы
   - Экранирование вывода (html/template делает автоматически)
   - Content-Security-Policy
   - Санитизация HTML (bluemonday)

3. **Что такое CSRF?**
   - Выполнение действий от имени пользователя
   - Защита: CSRF токены, SameSite cookies
   - Проверка Origin/Referer headers

4. **Как защититься от SSRF?**
   - Whitelist разрешённых хостов
   - Блокировка internal IP
   - Валидация URL схемы

5. **Какие security headers важны?**
   - X-Frame-Options (clickjacking)
   - Content-Security-Policy (XSS)
   - Strict-Transport-Security (HTTPS)
   - X-Content-Type-Options (MIME sniffing)
