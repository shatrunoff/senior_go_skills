# Security

## mTLS (Mutual TLS)

### Генерация сертификатов

```bash
# CA
openssl genrsa -out ca.key 4096
openssl req -new -x509 -days 365 -key ca.key -out ca.crt

# Server
openssl genrsa -out server.key 2048
openssl req -new -key server.key -out server.csr
openssl x509 -req -days 365 -in server.csr -CA ca.crt -CAkey ca.key -out server.crt

# Client
openssl genrsa -out client.key 2048
openssl req -new -key client.key -out client.csr
openssl x509 -req -days 365 -in client.csr -CA ca.crt -CAkey ca.key -out client.crt
```

### Server

```go
func main() {
    cert, _ := tls.LoadX509KeyPair("server.crt", "server.key")
    
    caCert, _ := os.ReadFile("ca.crt")
    caCertPool := x509.NewCertPool()
    caCertPool.AppendCertsFromPEM(caCert)
    
    tlsConfig := &tls.Config{
        Certificates: []tls.Certificate{cert},
        ClientCAs:    caCertPool,
        ClientAuth:   tls.RequireAndVerifyClientCert,
    }
    
    server := &http.Server{
        Addr:      ":8443",
        TLSConfig: tlsConfig,
    }
    
    server.ListenAndServeTLS("", "")
}
```

### Client

```go
func NewMTLSClient() *http.Client {
    cert, _ := tls.LoadX509KeyPair("client.crt", "client.key")
    
    caCert, _ := os.ReadFile("ca.crt")
    caCertPool := x509.NewCertPool()
    caCertPool.AppendCertsFromPEM(caCert)
    
    tlsConfig := &tls.Config{
        Certificates: []tls.Certificate{cert},
        RootCAs:      caCertPool,
    }
    
    return &http.Client{
        Transport: &http.Transport{
            TLSClientConfig: tlsConfig,
        },
    }
}
```

## Service-to-Service Auth

### JWT между сервисами

```go
// Service A генерирует токен
func (s *ServiceA) GenerateServiceToken() (string, error) {
    claims := jwt.MapClaims{
        "iss": "service-a",
        "aud": "service-b",
        "exp": time.Now().Add(5 * time.Minute).Unix(),
    }
    
    token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
    return token.SignedString(s.privateKey)
}

// Service B валидирует
func (s *ServiceB) ValidateServiceToken(tokenString string) error {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        return s.serviceAPublicKey, nil
    })
    
    if err != nil || !token.Valid {
        return ErrInvalidToken
    }
    
    claims := token.Claims.(jwt.MapClaims)
    if claims["aud"] != "service-b" {
        return ErrInvalidAudience
    }
    
    return nil
}
```

## Secrets Management

### Kubernetes Secrets

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: app-secrets
type: Opaque
stringData:
  db-password: "secret123"
```

```go
// Читаем из env
dbPassword := os.Getenv("DB_PASSWORD")
```

### HashiCorp Vault

```go
import vault "github.com/hashicorp/vault/api"

func GetSecret(path string) (string, error) {
    client, _ := vault.NewClient(vault.DefaultConfig())
    
    secret, err := client.Logical().Read(path)
    if err != nil {
        return "", err
    }
    
    return secret.Data["value"].(string), nil
}
```

### AWS Secrets Manager

```go
import "github.com/aws/aws-sdk-go-v2/service/secretsmanager"

func GetSecret(ctx context.Context, name string) (string, error) {
    result, err := client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
        SecretId: &name,
    })
    if err != nil {
        return "", err
    }
    
    return *result.SecretString, nil
}
```

## Network Policies (Kubernetes)

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: user-service-policy
spec:
  podSelector:
    matchLabels:
      app: user-service
  policyTypes:
    - Ingress
    - Egress
  ingress:
    - from:
        - podSelector:
            matchLabels:
              app: api-gateway
      ports:
        - port: 8080
  egress:
    - to:
        - podSelector:
            matchLabels:
              app: postgres
      ports:
        - port: 5432
```

## RBAC

```go
type Permission string

const (
    PermissionReadUsers  Permission = "users:read"
    PermissionWriteUsers Permission = "users:write"
)

type Role struct {
    Name        string
    Permissions []Permission
}

var roles = map[string]Role{
    "admin": {
        Permissions: []Permission{PermissionReadUsers, PermissionWriteUsers},
    },
    "viewer": {
        Permissions: []Permission{PermissionReadUsers},
    },
}

func (a *Auth) HasPermission(ctx context.Context, perm Permission) bool {
    claims := GetClaims(ctx)
    role, ok := roles[claims.Role]
    if !ok {
        return false
    }
    
    for _, p := range role.Permissions {
        if p == perm {
            return true
        }
    }
    return false
}

// Middleware
func RequirePermission(perm Permission) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if !auth.HasPermission(r.Context(), perm) {
                http.Error(w, "forbidden", http.StatusForbidden)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

## Input Validation

```go
import "github.com/go-playground/validator/v10"

type CreateUserRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Name     string `json:"name" validate:"required,min=1,max=100"`
    Age      int    `json:"age" validate:"gte=0,lte=150"`
    Password string `json:"password" validate:"required,min=8"`
}

var validate = validator.New()

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    json.NewDecoder(r.Body).Decode(&req)
    
    if err := validate.Struct(req); err != nil {
        // handle validation errors
        return
    }
    // ...
}
```

## Senior Tips

1. mTLS для service-to-service в production
2. Secrets в Vault/AWS SM, не в env напрямую
3. Network Policies — zero trust
4. Rotate secrets регулярно
5. Audit logging для security events
6. Input validation на каждом входе
