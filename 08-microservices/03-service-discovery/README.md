# Service Discovery

## Паттерны

### Client-Side Discovery

```
┌────────┐     1. Query      ┌──────────┐
│ Client │ ─────────────────►│ Registry │
└────────┘                   └──────────┘
     │                            ▲
     │ 2. Direct call             │ Register
     ▼                            │
┌────────┐                   ┌────────┐
│Service │                   │Service │
│   A    │                   │   B    │
└────────┘                   └────────┘
```

### Server-Side Discovery

```
┌────────┐     Request      ┌────────────┐     Forward     ┌────────┐
│ Client │ ────────────────►│Load Balancer│ ──────────────►│Service │
└────────┘                  └────────────┘                 └────────┘
                                  │
                                  │ Query
                                  ▼
                            ┌──────────┐
                            │ Registry │
                            └──────────┘
```

## Consul

### Регистрация сервиса

```go
import "github.com/hashicorp/consul/api"

func RegisterService(client *api.Client, name, host string, port int) error {
    registration := &api.AgentServiceRegistration{
        ID:      fmt.Sprintf("%s-%s-%d", name, host, port),
        Name:    name,
        Address: host,
        Port:    port,
        Check: &api.AgentServiceCheck{
            HTTP:     fmt.Sprintf("http://%s:%d/health", host, port),
            Interval: "10s",
            Timeout:  "5s",
        },
    }
    
    return client.Agent().ServiceRegister(registration)
}

func DeregisterService(client *api.Client, id string) error {
    return client.Agent().ServiceDeregister(id)
}
```

### Обнаружение сервиса

```go
func DiscoverService(client *api.Client, name string) ([]*api.ServiceEntry, error) {
    services, _, err := client.Health().Service(name, "", true, nil)
    return services, err
}

func GetServiceURL(client *api.Client, name string) (string, error) {
    services, err := DiscoverService(client, name)
    if err != nil {
        return "", err
    }
    if len(services) == 0 {
        return "", ErrServiceNotFound
    }
    
    // Round-robin или random
    svc := services[rand.Intn(len(services))]
    return fmt.Sprintf("http://%s:%d", svc.Service.Address, svc.Service.Port), nil
}
```

## Kubernetes DNS

```yaml
# Service
apiVersion: v1
kind: Service
metadata:
  name: user-service
  namespace: production
spec:
  selector:
    app: user-service
  ports:
    - port: 80
      targetPort: 8080
```

```go
// DNS имя: <service>.<namespace>.svc.cluster.local
// user-service.production.svc.cluster.local

func NewUserClient() *UserClient {
    return &UserClient{
        baseURL: "http://user-service.production.svc.cluster.local",
    }
}
```

## Headless Service (для gRPC)

```yaml
apiVersion: v1
kind: Service
metadata:
  name: user-service
spec:
  clusterIP: None  # headless
  selector:
    app: user-service
  ports:
    - port: 50051
```

```go
// gRPC с DNS resolver
conn, err := grpc.Dial(
    "dns:///user-service.production.svc.cluster.local:50051",
    grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
)
```

## Health Checks

```go
type HealthChecker struct {
    checks map[string]Check
}

type Check func(ctx context.Context) error

func (h *HealthChecker) Handler() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
        defer cancel()
        
        status := "healthy"
        results := make(map[string]string)
        
        for name, check := range h.checks {
            if err := check(ctx); err != nil {
                status = "unhealthy"
                results[name] = err.Error()
            } else {
                results[name] = "ok"
            }
        }
        
        resp := map[string]interface{}{
            "status": status,
            "checks": results,
        }
        
        if status == "unhealthy" {
            w.WriteHeader(http.StatusServiceUnavailable)
        }
        json.NewEncoder(w).Encode(resp)
    }
}

// Регистрация проверок
checker := &HealthChecker{checks: map[string]Check{
    "database": func(ctx context.Context) error {
        return db.PingContext(ctx)
    },
    "redis": func(ctx context.Context) error {
        return redis.Ping(ctx).Err()
    },
}}
```

## Graceful Shutdown

```go
func main() {
    // Регистрация в Consul
    consulClient.Agent().ServiceRegister(registration)
    
    server := &http.Server{Addr: ":8080", Handler: router}
    
    go server.ListenAndServe()
    
    // Ожидание сигнала
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    // Дерегистрация
    consulClient.Agent().ServiceDeregister(serviceID)
    
    // Graceful shutdown
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    server.Shutdown(ctx)
}
```

## Senior Tips

1. Kubernetes DNS — самый простой вариант в K8s
2. Consul — для гибридных/мультиоблачных сред
3. Health checks обязательны
4. Graceful shutdown: дерегистрация → drain connections → stop
5. Client-side load balancing для gRPC
