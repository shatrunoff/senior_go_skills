# Docker для Go разработчика

## Контейнер vs VM

```
┌─────────────────────────────────────────────────────────────────────┐
│           Virtual Machines              │         Containers        │
├─────────────────────────────────────────┼───────────────────────────┤
│  ┌─────┐ ┌─────┐ ┌─────┐               │  ┌─────┐ ┌─────┐ ┌─────┐  │
│  │App A│ │App B│ │App C│               │  │App A│ │App B│ │App C│  │
│  ├─────┤ ├─────┤ ├─────┤               │  ├─────┤ ├─────┤ ├─────┤  │
│  │Bins │ │Bins │ │Bins │               │  │Bins │ │Bins │ │Bins │  │
│  │Libs │ │Libs │ │Libs │               │  │Libs │ │Libs │ │Libs │  │
│  ├─────┤ ├─────┤ ├─────┤               │  └──┬──┘ └──┬──┘ └──┬──┘  │
│  │Guest│ │Guest│ │Guest│               │     └───────┼───────┘     │
│  │ OS  │ │ OS  │ │ OS  │               │      Container Runtime    │
│  └──┬──┘ └──┬──┘ └──┬──┘               │      (Docker Engine)      │
│     └───────┼───────┘                   │             │             │
│        Hypervisor                       │             │             │
│             │                           │             │             │
│        Host OS                          │        Host OS            │
│             │                           │             │             │
│      Infrastructure                     │      Infrastructure       │
└─────────────────────────────────────────┴───────────────────────────┘
```

| Аспект | VM | Container |
|--------|-----|-----------|
| Изоляция | Полная (hardware level) | Process level |
| Размер | GB | MB |
| Запуск | Минуты | Секунды |
| Overhead | Высокий | Низкий |
| Портативность | Средняя | Высокая |

---

## Dockerfile для Go

### Простой Dockerfile

```dockerfile
FROM golang:1.22-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main ./cmd/server

EXPOSE 8080

CMD ["./main"]
```

### Multi-stage Build (рекомендуется)

```dockerfile
# Stage 1: Build
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Кэширование зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники
COPY . .

# Сборка с оптимизациями
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o main ./cmd/server

# Stage 2: Runtime
FROM alpine:3.19

# Безопасность: non-root user
RUN adduser -D -g '' appuser

WORKDIR /app

# Копируем только бинарник
COPY --from=builder /app/main .

# CA certificates для HTTPS
RUN apk --no-cache add ca-certificates

USER appuser

EXPOSE 8080

CMD ["./main"]
```

### Scratch Image (минимальный размер)

```dockerfile
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Статическая сборка
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o main ./cmd/server

# Пустой образ
FROM scratch

# CA certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

COPY --from=builder /app/main /main

EXPOSE 8080

ENTRYPOINT ["/main"]
```

### Distroless (компромисс между scratch и alpine)

```dockerfile
FROM golang:1.22 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 go build -ldflags="-w -s" -o main ./cmd/server

FROM gcr.io/distroless/static-debian12

COPY --from=builder /app/main /main

EXPOSE 8080

ENTRYPOINT ["/main"]
```

---

## Сравнение базовых образов

| Образ | Размер | Shell | Package Manager | Безопасность |
|-------|--------|-------|-----------------|--------------|
| golang:1.22 | ~800MB | Да | apt | Средняя |
| golang:1.22-alpine | ~250MB | Да | apk | Хорошая |
| alpine:3.19 | ~7MB | Да | apk | Хорошая |
| distroless | ~2MB | Нет | Нет | Отличная |
| scratch | 0MB | Нет | Нет | Отличная |

---

## Оптимизация Docker образов

### 1. Порядок слоёв (кэширование)

```dockerfile
# ПЛОХО - любое изменение кода инвалидирует кэш зависимостей
COPY . .
RUN go mod download
RUN go build -o main .

# ХОРОШО - зависимости кэшируются отдельно
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o main .
```

### 2. .dockerignore

```dockerignore
# Git
.git
.gitignore

# IDE
.idea
.vscode
*.swp

# Build artifacts
bin/
dist/
*.exe

# Tests
*_test.go
testdata/

# Docs
*.md
docs/

# Docker
Dockerfile*
docker-compose*
```

### 3. Build arguments

```dockerfile
ARG GO_VERSION=1.22
FROM golang:${GO_VERSION}-alpine AS builder

ARG VERSION=dev
ARG COMMIT=unknown

RUN go build -ldflags="-X main.Version=${VERSION} -X main.Commit=${COMMIT}" \
    -o main ./cmd/server
```

```bash
docker build \
  --build-arg VERSION=1.2.3 \
  --build-arg COMMIT=$(git rev-parse --short HEAD) \
  -t myapp:1.2.3 .
```

### 4. Кэширование go mod в BuildKit

```dockerfile
# syntax=docker/dockerfile:1.4
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Mount cache для go mod
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=bind,source=go.mod,target=go.mod \
    --mount=type=bind,source=go.sum,target=go.sum \
    go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -o main ./cmd/server
```

---

## Docker Compose

### docker-compose.yml

```yaml
version: '3.8'

services:
  app:
    build:
      context: .
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://user:pass@db:5432/myapp?sslmode=disable
      - REDIS_URL=redis://redis:6379
    depends_on:
      db:
        condition: service_healthy
      redis:
        condition: service_started
    healthcheck:
      test: ["CMD", "wget", "-q", "--spider", "http://localhost:8080/health"]
      interval: 10s
      timeout: 5s
      retries: 3
    restart: unless-stopped

  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: user
      POSTGRES_PASSWORD: pass
      POSTGRES_DB: myapp
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U user -d myapp"]
      interval: 5s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data

  prometheus:
    image: prom/prometheus:latest
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
    ports:
      - "9090:9090"

  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    volumes:
      - grafana_data:/var/lib/grafana

volumes:
  postgres_data:
  redis_data:
  grafana_data:
```

### Development compose

```yaml
# docker-compose.dev.yml
version: '3.8'

services:
  app:
    build:
      context: .
      dockerfile: Dockerfile.dev
    volumes:
      - .:/app
      - go_mod_cache:/go/pkg/mod
    ports:
      - "8080:8080"
      - "2345:2345"  # Delve debugger
    environment:
      - ENV=development
    command: ["air", "-c", ".air.toml"]  # Hot reload

volumes:
  go_mod_cache:
```

```dockerfile
# Dockerfile.dev
FROM golang:1.22

WORKDIR /app

RUN go install github.com/cosmtrek/air@latest
RUN go install github.com/go-delve/delve/cmd/dlv@latest

COPY go.mod go.sum ./
RUN go mod download

CMD ["air"]
```

---

## Health Checks

### В приложении

```go
func healthHandler(w http.ResponseWriter, r *http.Request) {
    // Проверяем зависимости
    if err := db.Ping(); err != nil {
        w.WriteHeader(http.StatusServiceUnavailable)
        json.NewEncoder(w).Encode(map[string]string{
            "status": "unhealthy",
            "error":  "database unavailable",
        })
        return
    }

    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{
        "status": "healthy",
    })
}

// Liveness - приложение живо
func livenessHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
}

// Readiness - приложение готово принимать трафик
func readinessHandler(w http.ResponseWriter, r *http.Request) {
    if !isReady {
        w.WriteHeader(http.StatusServiceUnavailable)
        return
    }
    w.WriteHeader(http.StatusOK)
}
```

### В Dockerfile

```dockerfile
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:8080/health || exit 1
```

---

## Безопасность Docker

### 1. Non-root user

```dockerfile
# Создаём пользователя
RUN addgroup -g 1000 appgroup && \
    adduser -u 1000 -G appgroup -D appuser

# Переключаемся на пользователя
USER appuser
```

### 2. Read-only filesystem

```yaml
services:
  app:
    read_only: true
    tmpfs:
      - /tmp
```

### 3. Ограничение ресурсов

```yaml
services:
  app:
    deploy:
      resources:
        limits:
          cpus: '0.5'
          memory: 512M
        reservations:
          cpus: '0.25'
          memory: 256M
```

### 4. Security scanning

```bash
# Trivy
docker run --rm -v /var/run/docker.sock:/var/run/docker.sock \
    aquasec/trivy image myapp:latest

# Snyk
snyk container test myapp:latest
```

### 5. Не хранить секреты в образе

```dockerfile
# ПЛОХО
ENV API_KEY=secret123

# ХОРОШО - передавать при запуске
# docker run -e API_KEY=secret123 myapp
```

---

## Docker команды

```bash
# Сборка
docker build -t myapp:latest .
docker build -t myapp:latest --no-cache .
docker build -t myapp:latest --target builder .  # Конкретный stage

# Запуск
docker run -d -p 8080:8080 --name myapp myapp:latest
docker run -it --rm myapp:latest /bin/sh  # Интерактивно
docker run -e ENV=prod -v $(pwd)/config:/app/config myapp:latest

# Логи
docker logs myapp
docker logs -f myapp  # Follow
docker logs --tail 100 myapp

# Отладка
docker exec -it myapp /bin/sh
docker inspect myapp
docker stats myapp

# Очистка
docker system prune -a  # Удалить всё неиспользуемое
docker image prune      # Только образы
docker volume prune     # Только volumes
```

---

## Multi-platform builds

```bash
# Создаём builder
docker buildx create --name mybuilder --use

# Сборка для нескольких платформ
docker buildx build \
    --platform linux/amd64,linux/arm64 \
    -t myapp:latest \
    --push .
```

```dockerfile
FROM --platform=$BUILDPLATFORM golang:1.22-alpine AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /app
COPY . .

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -o main ./cmd/server

FROM alpine:3.19
COPY --from=builder /app/main /main
CMD ["/main"]
```

---

## Вопросы на собеседовании

### Базовые

1. **Что такое Docker и зачем он нужен?**
   - Платформа контейнеризации
   - Изоляция приложений
   - Воспроизводимость окружения
   - Упрощение деплоя

2. **Разница между image и container?**
   - Image: read-only шаблон (класс)
   - Container: запущенный instance image (объект)
   - Из одного image можно создать много containers

3. **Что такое Docker layer?**
   - Каждая инструкция в Dockerfile создаёт слой
   - Слои кэшируются
   - Изменение слоя инвалидирует все последующие

4. **Разница между CMD и ENTRYPOINT?**
   - ENTRYPOINT: основная команда (не переопределяется легко)
   - CMD: аргументы по умолчанию (легко переопределить)
   - `ENTRYPOINT ["app"]` + `CMD ["--help"]` → `app --help`

5. **Разница между COPY и ADD?**
   - COPY: просто копирует файлы
   - ADD: копирует + распаковывает архивы + URL
   - Рекомендуется COPY (более предсказуемо)

### Продвинутые

6. **Как уменьшить размер Docker образа?**
   - Multi-stage builds
   - Минимальные базовые образы (alpine, distroless, scratch)
   - Удаление ненужных файлов
   - Объединение RUN команд
   - .dockerignore

7. **Что такое multi-stage build и зачем?**
   - Несколько FROM в одном Dockerfile
   - Сборка в одном stage, runtime в другом
   - Финальный образ не содержит build tools

8. **Как работает кэширование слоёв?**
   - Docker сравнивает инструкции и контекст
   - При изменении слой и все последующие пересобираются
   - Порядок инструкций важен для кэширования

9. **Как передать секреты в Docker?**
   - Environment variables при запуске
   - Docker secrets (Swarm)
   - Mount volumes с секретами
   - BuildKit secrets для build-time

10. **Что такое Docker networking?**
    - bridge: default, изолированная сеть
    - host: использует сеть хоста
    - none: без сети
    - overlay: для Swarm/multi-host

11. **Как организовать логирование в Docker?**
    - Писать в stdout/stderr
    - Docker logging drivers (json-file, syslog, fluentd)
    - Централизованный сбор (ELK, Loki)

12. **Что такое Docker volumes и зачем?**
    - Персистентное хранение данных
    - Данные сохраняются при удалении контейнера
    - Типы: named volumes, bind mounts, tmpfs

13. **Как отлаживать приложение в Docker?**
    - docker logs
    - docker exec -it container /bin/sh
    - Remote debugging (Delve)
    - docker inspect

14. **Best practices для Dockerfile?**
    - Один процесс на контейнер
    - Non-root user
    - Multi-stage builds
    - Правильный порядок слоёв
    - Health checks
    - Минимальный базовый образ

15. **Как обеспечить безопасность Docker?**
    - Non-root user
    - Read-only filesystem
    - Ограничение ресурсов
    - Security scanning (Trivy, Snyk)
    - Не хранить секреты в образе
    - Обновлять базовые образы
