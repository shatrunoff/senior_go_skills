# Secrets Management в Go

## Проблема секретов

```
┌─────────────────────────────────────────────────────────────────┐
│                    ГДЕ НЕ ХРАНИТЬ СЕКРЕТЫ                        │
├─────────────────────────────────────────────────────────────────┤
│  ✗ В коде                    ✗ В git                            │
│  ✗ В конфигах без шифрования ✗ В логах                          │
│  ✗ В environment без защиты  ✗ В комментариях                   │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                    ГДЕ ХРАНИТЬ СЕКРЕТЫ                           │
├─────────────────────────────────────────────────────────────────┤
│  ✓ HashiCorp Vault           ✓ AWS Secrets Manager              │
│  ✓ Azure Key Vault           ✓ GCP Secret Manager               │
│  ✓ Kubernetes Secrets        ✓ SOPS (encrypted files)           │
└─────────────────────────────────────────────────────────────────┘
```

---

## HashiCorp Vault

### Клиент

```go
import (
    vault "github.com/hashicorp/vault/api"
)

type VaultClient struct {
    client *vault.Client
}

func NewVaultClient(addr, token string) (*VaultClient, error) {
    config := vault.DefaultConfig()
    config.Address = addr

    client, err := vault.NewClient(config)
    if err != nil {
        return nil, err
    }

    client.SetToken(token)

    return &VaultClient{client: client}, nil
}

// Чтение секрета
func (v *VaultClient) GetSecret(path string) (map[string]interface{}, error) {
    secret, err := v.client.Logical().Read(path)
    if err != nil {
        return nil, err
    }
    if secret == nil {
        return nil, errors.New("secret not found")
    }

    // KV v2
    if data, ok := secret.Data["data"].(map[string]interface{}); ok {
        return data, nil
    }

    // KV v1
    return secret.Data, nil
}

// Запись секрета
func (v *VaultClient) PutSecret(path string, data map[string]interface{}) error {
    // KV v2
    _, err := v.client.Logical().Write(path, map[string]interface{}{
        "data": data,
    })
    return err
}
```

### Использование

```go
func main() {
    client, err := NewVaultClient(
        os.Getenv("VAULT_ADDR"),
        os.Getenv("VAULT_TOKEN"),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Получаем секреты БД
    secrets, err := client.GetSecret("secret/data/myapp/database")
    if err != nil {
        log.Fatal(err)
    }

    dbHost := secrets["host"].(string)
    dbPassword := secrets["password"].(string)

    // Подключаемся к БД
    dsn := fmt.Sprintf("postgres://user:%s@%s/db", dbPassword, dbHost)
    db, _ := sql.Open("postgres", dsn)
}
```

### AppRole Authentication

```go
func NewVaultClientWithAppRole(addr, roleID, secretID string) (*VaultClient, error) {
    config := vault.DefaultConfig()
    config.Address = addr

    client, err := vault.NewClient(config)
    if err != nil {
        return nil, err
    }

    // Аутентификация через AppRole
    data := map[string]interface{}{
        "role_id":   roleID,
        "secret_id": secretID,
    }

    resp, err := client.Logical().Write("auth/approle/login", data)
    if err != nil {
        return nil, err
    }

    client.SetToken(resp.Auth.ClientToken)

    return &VaultClient{client: client}, nil
}
```

### Автоматическое обновление токена

```go
type VaultClient struct {
    client  *vault.Client
    renewal *vault.Renewer
}

func (v *VaultClient) StartRenewal(ctx context.Context) error {
    secret, err := v.client.Auth().Token().LookupSelf()
    if err != nil {
        return err
    }

    renewer, err := v.client.NewLifetimeWatcher(&vault.LifetimeWatcherInput{
        Secret: secret,
    })
    if err != nil {
        return err
    }

    v.renewal = renewer
    go renewer.Start()

    go func() {
        for {
            select {
            case <-ctx.Done():
                renewer.Stop()
                return
            case err := <-renewer.DoneCh():
                if err != nil {
                    log.Printf("Renewal error: %v", err)
                }
                return
            case renewal := <-renewer.RenewCh():
                log.Printf("Token renewed, new TTL: %d", renewal.Secret.Auth.LeaseDuration)
            }
        }
    }()

    return nil
}
```

---

## AWS Secrets Manager

```go
import (
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type AWSSecretsClient struct {
    client *secretsmanager.Client
}

func NewAWSSecretsClient(ctx context.Context) (*AWSSecretsClient, error) {
    cfg, err := config.LoadDefaultConfig(ctx)
    if err != nil {
        return nil, err
    }

    return &AWSSecretsClient{
        client: secretsmanager.NewFromConfig(cfg),
    }, nil
}

func (c *AWSSecretsClient) GetSecret(ctx context.Context, secretName string) (map[string]string, error) {
    input := &secretsmanager.GetSecretValueInput{
        SecretId: &secretName,
    }

    result, err := c.client.GetSecretValue(ctx, input)
    if err != nil {
        return nil, err
    }

    var secrets map[string]string
    if err := json.Unmarshal([]byte(*result.SecretString), &secrets); err != nil {
        return nil, err
    }

    return secrets, nil
}

// Использование
func main() {
    ctx := context.Background()
    client, _ := NewAWSSecretsClient(ctx)

    secrets, _ := client.GetSecret(ctx, "myapp/production/database")
    
    dbPassword := secrets["password"]
}
```

### Кэширование секретов

```go
import "github.com/aws/aws-secretsmanager-caching-go/secretcache"

func NewCachedSecretsClient() (*secretcache.Cache, error) {
    config := secretcache.CacheConfig{
        MaxCacheSize: 100,
        ExpiryWindow: 10 * time.Minute,
    }

    return secretcache.New(
        func(c *secretcache.Cache) { c.CacheConfig = config },
    )
}

func main() {
    cache, _ := NewCachedSecretsClient()
    
    // Автоматическое кэширование
    secret, _ := cache.GetSecretString("myapp/database")
}
```

---

## Kubernetes Secrets

### Монтирование как файлы

```yaml
apiVersion: v1
kind: Pod
spec:
  containers:
    - name: app
      volumeMounts:
        - name: secrets
          mountPath: /etc/secrets
          readOnly: true
  volumes:
    - name: secrets
      secret:
        secretName: myapp-secrets
```

```go
func LoadSecretsFromFiles(dir string) (map[string]string, error) {
    secrets := make(map[string]string)

    files, err := os.ReadDir(dir)
    if err != nil {
        return nil, err
    }

    for _, file := range files {
        if file.IsDir() {
            continue
        }

        content, err := os.ReadFile(filepath.Join(dir, file.Name()))
        if err != nil {
            return nil, err
        }

        secrets[file.Name()] = strings.TrimSpace(string(content))
    }

    return secrets, nil
}

func main() {
    secrets, _ := LoadSecretsFromFiles("/etc/secrets")
    dbPassword := secrets["db-password"]
}
```

### External Secrets Operator

```yaml
apiVersion: external-secrets.io/v1beta1
kind: ExternalSecret
metadata:
  name: myapp-secrets
spec:
  refreshInterval: 1h
  secretStoreRef:
    name: vault-backend
    kind: ClusterSecretStore
  target:
    name: myapp-secrets
  data:
    - secretKey: db-password
      remoteRef:
        key: secret/data/myapp/database
        property: password
```

---

## SOPS (Secrets OPerationS)

Шифрование файлов конфигурации.

```yaml
# secrets.yaml (зашифрованный)
database:
    host: ENC[AES256_GCM,data:abc123...]
    password: ENC[AES256_GCM,data:xyz789...]
sops:
    kms:
        - arn: arn:aws:kms:us-east-1:123456789:key/abc-123
```

```go
import "go.mozilla.org/sops/v3/decrypt"

func LoadEncryptedConfig(filename string) (map[string]interface{}, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        return nil, err
    }

    decrypted, err := decrypt.Data(data, "yaml")
    if err != nil {
        return nil, err
    }

    var config map[string]interface{}
    if err := yaml.Unmarshal(decrypted, &config); err != nil {
        return nil, err
    }

    return config, nil
}
```

---

## Environment Variables (базовый уровень)

```go
type Config struct {
    DatabaseURL string `env:"DATABASE_URL,required"`
    JWTSecret   string `env:"JWT_SECRET,required"`
    APIKey      string `env:"API_KEY"`
    Debug       bool   `env:"DEBUG" envDefault:"false"`
}

func LoadConfig() (*Config, error) {
    var cfg Config
    if err := env.Parse(&cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}
```

### Защита environment variables

```go
// Очистка после использования
func main() {
    secret := os.Getenv("JWT_SECRET")
    os.Unsetenv("JWT_SECRET") // Удаляем из env
    
    // Используем secret
    // ...
    
    // Очищаем из памяти (не гарантировано, но лучше чем ничего)
    secret = ""
}
```

---

## Ротация секретов

### Паттерн двойного чтения

```go
type SecretProvider struct {
    primary   SecretsClient
    secondary SecretsClient
    cache     map[string]cachedSecret
    mu        sync.RWMutex
}

type cachedSecret struct {
    value     string
    expiresAt time.Time
}

func (p *SecretProvider) GetSecret(ctx context.Context, key string) (string, error) {
    // Проверяем кэш
    p.mu.RLock()
    if cached, ok := p.cache[key]; ok && time.Now().Before(cached.expiresAt) {
        p.mu.RUnlock()
        return cached.value, nil
    }
    p.mu.RUnlock()

    // Пробуем primary
    value, err := p.primary.GetSecret(ctx, key)
    if err != nil {
        // Fallback на secondary (старая версия секрета)
        value, err = p.secondary.GetSecret(ctx, key)
        if err != nil {
            return "", err
        }
    }

    // Кэшируем
    p.mu.Lock()
    p.cache[key] = cachedSecret{
        value:     value,
        expiresAt: time.Now().Add(5 * time.Minute),
    }
    p.mu.Unlock()

    return value, nil
}
```

### Graceful rotation для БД

```go
type DBPool struct {
    current *sql.DB
    next    *sql.DB
    mu      sync.RWMutex
}

func (p *DBPool) RotateCredentials(ctx context.Context, newDSN string) error {
    // Создаём новое подключение
    newDB, err := sql.Open("postgres", newDSN)
    if err != nil {
        return err
    }

    // Проверяем подключение
    if err := newDB.PingContext(ctx); err != nil {
        newDB.Close()
        return err
    }

    p.mu.Lock()
    oldDB := p.current
    p.current = newDB
    p.mu.Unlock()

    // Даём время на завершение текущих запросов
    time.Sleep(30 * time.Second)

    // Закрываем старое подключение
    if oldDB != nil {
        oldDB.Close()
    }

    return nil
}

func (p *DBPool) DB() *sql.DB {
    p.mu.RLock()
    defer p.mu.RUnlock()
    return p.current
}
```

---

## Шифрование секретов в памяти

```go
import "github.com/awnumar/memguard"

func main() {
    // Инициализация memguard
    memguard.CatchInterrupt()
    defer memguard.Purge()

    // Создаём защищённый буфер
    secret, err := memguard.NewImmutableFromBytes([]byte("my-secret"))
    if err != nil {
        log.Fatal(err)
    }
    defer secret.Destroy()

    // Использование
    useSecret(secret.Bytes())
}

// Для строк
func SecureString(s string) *memguard.LockedBuffer {
    buf, _ := memguard.NewImmutableFromBytes([]byte(s))
    return buf
}
```

---

## Best Practices

### 1. Никогда не логировать секреты

```go
// ПЛОХО
log.Printf("Connecting with password: %s", password)

// ХОРОШО
log.Printf("Connecting to database at %s", host)
```

### 2. Использовать короткоживущие токены

```go
// Vault dynamic secrets
func GetDatabaseCredentials(client *VaultClient) (*DBCreds, error) {
    secret, err := client.client.Logical().Read("database/creds/myapp-role")
    if err != nil {
        return nil, err
    }

    return &DBCreds{
        Username: secret.Data["username"].(string),
        Password: secret.Data["password"].(string),
        TTL:      time.Duration(secret.LeaseDuration) * time.Second,
    }, nil
}
```

### 3. Аудит доступа к секретам

```go
func (c *SecretsClient) GetSecret(ctx context.Context, key string) (string, error) {
    // Логируем доступ (без значения!)
    log.Info("secret access",
        "key", key,
        "user", GetUserFromContext(ctx),
        "service", GetServiceName(),
    )

    return c.client.GetSecret(ctx, key)
}
```

### 4. Разделение секретов по окружениям

```
vault/
├── secret/
│   ├── dev/
│   │   └── myapp/
│   ├── staging/
│   │   └── myapp/
│   └── prod/
│       └── myapp/
```

---

## Вопросы на собеседовании

1. **Почему нельзя хранить секреты в git?**
   - История git сохраняет всё навсегда
   - Даже после удаления секрет остаётся в истории
   - Репозиторий может быть скомпрометирован

2. **Vault vs AWS Secrets Manager?**
   - Vault: self-hosted, больше возможностей, сложнее
   - AWS SM: managed, проще, интеграция с AWS
   - Выбор зависит от инфраструктуры

3. **Как ротировать секреты без даунтайма?**
   - Поддержка нескольких версий секрета
   - Graceful переключение
   - Dynamic secrets (Vault)

4. **Что такое dynamic secrets?**
   - Секреты генерируются по запросу
   - Короткий TTL
   - Автоматический отзыв
   - Пример: временные credentials для БД

5. **Как защитить секреты в памяти?**
   - memguard для защиты от memory dumps
   - Очистка после использования
   - Минимизация времени жизни в памяти
