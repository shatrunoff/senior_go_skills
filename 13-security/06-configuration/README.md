# Configuration Management в Go

## 12-Factor App: Config

```
┌─────────────────────────────────────────────────────────────────┐
│                    CONFIGURATION SOURCES                         │
├─────────────────────────────────────────────────────────────────┤
│  Priority (low → high):                                          │
│                                                                  │
│  1. Default values (в коде)                                      │
│  2. Config files (config.yaml)                                   │
│  3. Environment variables                                        │
│  4. Command-line flags                                           │
│  5. Remote config (Consul, etcd)                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

## Viper - универсальное решение

### Установка

```bash
go get github.com/spf13/viper
```

### Базовое использование

```go
import "github.com/spf13/viper"

func InitConfig() error {
    // Имя файла конфигурации (без расширения)
    viper.SetConfigName("config")
    
    // Пути поиска
    viper.AddConfigPath(".")
    viper.AddConfigPath("/etc/myapp/")
    viper.AddConfigPath("$HOME/.myapp")
    
    // Тип файла
    viper.SetConfigType("yaml")
    
    // Значения по умолчанию
    viper.SetDefault("server.port", 8080)
    viper.SetDefault("server.timeout", "30s")
    viper.SetDefault("database.max_connections", 10)
    
    // Чтение конфигурации
    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); ok {
            // Файл не найден - используем defaults и env
            return nil
        }
        return err
    }
    
    return nil
}

func main() {
    if err := InitConfig(); err != nil {
        log.Fatal(err)
    }
    
    port := viper.GetInt("server.port")
    timeout := viper.GetDuration("server.timeout")
    dbHost := viper.GetString("database.host")
}
```

### config.yaml

```yaml
server:
  port: 8080
  host: "0.0.0.0"
  timeout: 30s
  read_timeout: 10s
  write_timeout: 10s

database:
  host: localhost
  port: 5432
  name: myapp
  user: postgres
  max_connections: 25
  max_idle_connections: 5

redis:
  host: localhost
  port: 6379
  db: 0

logging:
  level: info
  format: json

features:
  enable_cache: true
  enable_metrics: true
```

### Environment Variables

```go
func InitConfig() error {
    // Автоматическая привязка env vars
    viper.AutomaticEnv()
    
    // Замена точек на подчёркивания
    // database.host → DATABASE_HOST
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    
    // Префикс для env vars
    viper.SetEnvPrefix("MYAPP")
    // MYAPP_DATABASE_HOST → database.host
    
    // Явная привязка
    viper.BindEnv("database.password", "DB_PASSWORD")
    
    return viper.ReadInConfig()
}
```

### Структура конфигурации

```go
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    Logging  LoggingConfig  `mapstructure:"logging"`
}

type ServerConfig struct {
    Port         int           `mapstructure:"port"`
    Host         string        `mapstructure:"host"`
    Timeout      time.Duration `mapstructure:"timeout"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout"`
    WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type DatabaseConfig struct {
    Host            string `mapstructure:"host"`
    Port            int    `mapstructure:"port"`
    Name            string `mapstructure:"name"`
    User            string `mapstructure:"user"`
    Password        string `mapstructure:"password"`
    MaxConnections  int    `mapstructure:"max_connections"`
    MaxIdleConns    int    `mapstructure:"max_idle_connections"`
}

func LoadConfig() (*Config, error) {
    if err := InitConfig(); err != nil {
        return nil, err
    }
    
    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, err
    }
    
    return &cfg, nil
}
```

### Hot Reload

```go
func WatchConfig(onChange func()) {
    viper.WatchConfig()
    viper.OnConfigChange(func(e fsnotify.Event) {
        log.Printf("Config file changed: %s", e.Name)
        onChange()
    })
}

func main() {
    cfg, _ := LoadConfig()
    
    WatchConfig(func() {
        newCfg, err := LoadConfig()
        if err != nil {
            log.Printf("Failed to reload config: %v", err)
            return
        }
        // Обновляем конфигурацию
        cfg = newCfg
        log.Println("Config reloaded")
    })
}
```

---

## envconfig - простой вариант

```go
import "github.com/kelseyhightower/envconfig"

type Config struct {
    Port        int           `envconfig:"PORT" default:"8080"`
    Host        string        `envconfig:"HOST" default:"0.0.0.0"`
    DatabaseURL string        `envconfig:"DATABASE_URL" required:"true"`
    Debug       bool          `envconfig:"DEBUG" default:"false"`
    Timeout     time.Duration `envconfig:"TIMEOUT" default:"30s"`
    AllowedIPs  []string      `envconfig:"ALLOWED_IPS" default:"127.0.0.1"`
}

func LoadConfig() (*Config, error) {
    var cfg Config
    if err := envconfig.Process("MYAPP", &cfg); err != nil {
        return nil, err
    }
    return &cfg, nil
}

// MYAPP_PORT=8080
// MYAPP_DATABASE_URL=postgres://...
// MYAPP_ALLOWED_IPS=10.0.0.1,10.0.0.2
```

---

## Конфигурация по окружениям

### Структура файлов

```
config/
├── config.yaml          # Базовая конфигурация
├── config.dev.yaml      # Development overrides
├── config.staging.yaml  # Staging overrides
└── config.prod.yaml     # Production overrides
```

### Загрузка по окружению

```go
func InitConfig() error {
    env := os.Getenv("APP_ENV")
    if env == "" {
        env = "dev"
    }
    
    // Базовая конфигурация
    viper.SetConfigName("config")
    viper.AddConfigPath("./config")
    if err := viper.ReadInConfig(); err != nil {
        return err
    }
    
    // Конфигурация окружения (override)
    viper.SetConfigName("config." + env)
    if err := viper.MergeInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return err
        }
    }
    
    viper.AutomaticEnv()
    
    return nil
}
```

### config.yaml (base)

```yaml
server:
  port: 8080
  timeout: 30s

logging:
  level: info
  format: json

features:
  enable_cache: true
```

### config.dev.yaml

```yaml
server:
  port: 3000

logging:
  level: debug
  format: text

database:
  host: localhost
```

### config.prod.yaml

```yaml
server:
  timeout: 10s

logging:
  level: warn

database:
  max_connections: 100
```

---

## Валидация конфигурации

```go
import "github.com/go-playground/validator/v10"

type Config struct {
    Server   ServerConfig   `mapstructure:"server" validate:"required"`
    Database DatabaseConfig `mapstructure:"database" validate:"required"`
}

type ServerConfig struct {
    Port    int           `mapstructure:"port" validate:"required,min=1,max=65535"`
    Host    string        `mapstructure:"host" validate:"required,ip|hostname"`
    Timeout time.Duration `mapstructure:"timeout" validate:"required,min=1s,max=5m"`
}

type DatabaseConfig struct {
    Host           string `mapstructure:"host" validate:"required"`
    Port           int    `mapstructure:"port" validate:"required,min=1,max=65535"`
    Name           string `mapstructure:"name" validate:"required,min=1,max=63"`
    User           string `mapstructure:"user" validate:"required"`
    Password       string `mapstructure:"password" validate:"required,min=8"`
    MaxConnections int    `mapstructure:"max_connections" validate:"min=1,max=1000"`
}

var validate = validator.New()

func LoadConfig() (*Config, error) {
    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, err
    }
    
    if err := validate.Struct(&cfg); err != nil {
        return nil, fmt.Errorf("config validation failed: %w", err)
    }
    
    return &cfg, nil
}
```

---

## Feature Flags

```go
type FeatureFlags struct {
    EnableNewUI      bool `mapstructure:"enable_new_ui"`
    EnableBetaAPI    bool `mapstructure:"enable_beta_api"`
    MaxUploadSizeMB  int  `mapstructure:"max_upload_size_mb"`
    AllowedCountries []string `mapstructure:"allowed_countries"`
}

type Config struct {
    Features FeatureFlags `mapstructure:"features"`
}

// Использование
func handler(w http.ResponseWriter, r *http.Request) {
    if cfg.Features.EnableNewUI {
        renderNewUI(w, r)
    } else {
        renderOldUI(w, r)
    }
}
```

### Feature Flags с remote config

```go
import "github.com/spf13/viper"

func InitRemoteConfig() error {
    // Consul
    viper.AddRemoteProvider("consul", "localhost:8500", "myapp/config")
    viper.SetConfigType("json")
    
    if err := viper.ReadRemoteConfig(); err != nil {
        return err
    }
    
    // Watch for changes
    go func() {
        for {
            time.Sleep(time.Second * 5)
            
            err := viper.WatchRemoteConfig()
            if err != nil {
                log.Printf("Error watching remote config: %v", err)
                continue
            }
        }
    }()
    
    return nil
}
```

---

## Конфигурация для разных компонентов

```go
// Dependency Injection с конфигурацией
type App struct {
    config   *Config
    db       *sql.DB
    cache    *redis.Client
    server   *http.Server
}

func NewApp(cfg *Config) (*App, error) {
    app := &App{config: cfg}
    
    // Database
    db, err := sql.Open("postgres", cfg.Database.DSN())
    if err != nil {
        return nil, err
    }
    db.SetMaxOpenConns(cfg.Database.MaxConnections)
    db.SetMaxIdleConns(cfg.Database.MaxIdleConns)
    app.db = db
    
    // Redis
    app.cache = redis.NewClient(&redis.Options{
        Addr:     cfg.Redis.Addr(),
        Password: cfg.Redis.Password,
        DB:       cfg.Redis.DB,
    })
    
    // HTTP Server
    app.server = &http.Server{
        Addr:         cfg.Server.Addr(),
        ReadTimeout:  cfg.Server.ReadTimeout,
        WriteTimeout: cfg.Server.WriteTimeout,
    }
    
    return app, nil
}

func (c *DatabaseConfig) DSN() string {
    return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
        c.User, c.Password, c.Host, c.Port, c.Name)
}

func (c *ServerConfig) Addr() string {
    return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c *RedisConfig) Addr() string {
    return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
```

---

## CLI Flags с Cobra

```go
import (
    "github.com/spf13/cobra"
    "github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
    Use:   "myapp",
    Short: "My application",
    Run:   run,
}

func init() {
    cobra.OnInitialize(initConfig)
    
    // Persistent flags (для всех команд)
    rootCmd.PersistentFlags().StringP("config", "c", "", "config file path")
    rootCmd.PersistentFlags().String("log-level", "info", "log level")
    
    // Привязка к viper
    viper.BindPFlag("logging.level", rootCmd.PersistentFlags().Lookup("log-level"))
}

func initConfig() {
    cfgFile, _ := rootCmd.Flags().GetString("config")
    
    if cfgFile != "" {
        viper.SetConfigFile(cfgFile)
    } else {
        viper.SetConfigName("config")
        viper.AddConfigPath(".")
    }
    
    viper.AutomaticEnv()
    viper.ReadInConfig()
}

func main() {
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}
```

---

## Безопасность конфигурации

### Не логировать секреты

```go
func (c *Config) String() string {
    // Безопасное представление для логов
    return fmt.Sprintf("Config{Server: %s:%d, Database: %s@%s}",
        c.Server.Host, c.Server.Port,
        c.Database.User, c.Database.Host)
}

// Или с маскированием
func (c *DatabaseConfig) SafeString() string {
    return fmt.Sprintf("postgres://%s:***@%s:%d/%s",
        c.User, c.Host, c.Port, c.Name)
}
```

### Разделение секретов и конфигурации

```go
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
}

type Secrets struct {
    DatabasePassword string
    JWTSecret        string
    APIKeys          map[string]string
}

func LoadAll() (*Config, *Secrets, error) {
    // Конфигурация из файла
    cfg, err := LoadConfig()
    if err != nil {
        return nil, nil, err
    }
    
    // Секреты из Vault/env
    secrets, err := LoadSecrets()
    if err != nil {
        return nil, nil, err
    }
    
    return cfg, secrets, nil
}
```

---

## Тестирование с конфигурацией

```go
func TestWithConfig(t *testing.T) {
    // Тестовая конфигурация
    viper.Set("database.host", "localhost")
    viper.Set("database.port", 5432)
    
    cfg, err := LoadConfig()
    require.NoError(t, err)
    
    assert.Equal(t, "localhost", cfg.Database.Host)
}

// Или через файл
func TestWithConfigFile(t *testing.T) {
    viper.SetConfigFile("testdata/config.test.yaml")
    viper.ReadInConfig()
    
    cfg, _ := LoadConfig()
    // ...
}

// Изоляция тестов
func TestIsolated(t *testing.T) {
    v := viper.New() // Новый instance
    v.Set("key", "value")
    // Не влияет на глобальный viper
}
```

---

## Вопросы на собеседовании

1. **Порядок приоритета источников конфигурации?**
   - Defaults < Config file < Env vars < CLI flags
   - Более специфичные источники переопределяют общие

2. **Как организовать конфигурацию для разных окружений?**
   - Базовый файл + override файлы по окружению
   - Или env vars для различий
   - 12-factor: конфигурация в окружении

3. **Как валидировать конфигурацию?**
   - Struct tags с validator
   - Проверка при старте приложения
   - Fail fast при невалидной конфигурации

4. **Как реализовать hot reload?**
   - viper.WatchConfig()
   - fsnotify для отслеживания изменений
   - Graceful применение новой конфигурации

5. **Как разделить конфигурацию и секреты?**
   - Конфигурация в файлах/env
   - Секреты в Vault/Secrets Manager
   - Разные механизмы загрузки
