# CI/CD для Go разработчика

## CI/CD Pipeline

```
┌─────────────────────────────────────────────────────────────────────┐
│                        CI/CD Pipeline                                │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌──────┐   ┌──────┐   ┌──────┐   ┌──────┐   ┌──────┐   ┌──────┐   │
│  │ Code │──▶│Build │──▶│ Test │──▶│ Scan │──▶│Deploy│──▶│Monitor│  │
│  │      │   │      │   │      │   │      │   │      │   │      │   │
│  └──────┘   └──────┘   └──────┘   └──────┘   └──────┘   └──────┘   │
│                                                                      │
│  ├─────────── Continuous Integration ───────────┤                   │
│                                                                      │
│  ├──────────────────── Continuous Delivery ─────────────────────┤   │
│                                                                      │
│  ├──────────────────── Continuous Deployment ───────────────────────┤│
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

## CI vs CD

| Аспект | CI | CD (Delivery) | CD (Deployment) |
|--------|-----|---------------|-----------------|
| Цель | Интеграция кода | Готовность к релизу | Автоматический релиз |
| Триггер | Каждый commit | После CI | После CI |
| Деплой | Нет | Manual approval | Автоматический |
| Окружение | - | Staging | Production |

---

## GitHub Actions

### Базовый workflow для Go

```yaml
# .github/workflows/ci.yml
name: CI

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

env:
  GO_VERSION: '1.22'

jobs:
  lint:
    name: Lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: ${{ env.GO_VERSION }}

      - name: golangci-lint
        uses: golangci/golangci-lint-action@v4
        with:
          version: latest

  test:
    name: Test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: ${{ env.GO_VERSION }}

      - name: Run tests
        run: go test -v -race -coverprofile=coverage.out ./...

      - name: Upload coverage
        uses: codecov/codecov-action@v4
        with:
          files: ./coverage.out

  build:
    name: Build
    runs-on: ubuntu-latest
    needs: [lint, test]
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: ${{ env.GO_VERSION }}

      - name: Build
        run: |
          CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/app ./cmd/server

      - name: Upload artifact
        uses: actions/upload-artifact@v4
        with:
          name: app
          path: bin/app
```

### Docker Build и Push

```yaml
# .github/workflows/docker.yml
name: Docker

on:
  push:
    branches: [main]
    tags: ['v*']

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  build-and-push:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write

    steps:
      - uses: actions/checkout@v4

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3

      - name: Log in to Container Registry
        uses: docker/login-action@v3
        with:
          registry: ${{ env.REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Extract metadata
        id: meta
        uses: docker/metadata-action@v5
        with:
          images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
          tags: |
            type=ref,event=branch
            type=semver,pattern={{version}}
            type=semver,pattern={{major}}.{{minor}}
            type=sha

      - name: Build and push
        uses: docker/build-push-action@v5
        with:
          context: .
          push: true
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max
          platforms: linux/amd64,linux/arm64
```

### Полный CI/CD Pipeline

```yaml
# .github/workflows/cicd.yml
name: CI/CD

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]
  release:
    types: [published]

env:
  GO_VERSION: '1.22'
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}

jobs:
  # ============ CI ============
  lint:
    name: Lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ env.GO_VERSION }}
      - uses: golangci/golangci-lint-action@v4

  test:
    name: Test
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16-alpine
        env:
          POSTGRES_USER: test
          POSTGRES_PASSWORD: test
          POSTGRES_DB: testdb
        ports:
          - 5432:5432
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5

    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ env.GO_VERSION }}

      - name: Run unit tests
        run: go test -v -race -coverprofile=coverage.out ./...

      - name: Run integration tests
        env:
          DATABASE_URL: postgres://test:test@localhost:5432/testdb?sslmode=disable
        run: go test -v -tags=integration ./...

      - name: Upload coverage
        uses: codecov/codecov-action@v4

  security:
    name: Security Scan
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Run Trivy vulnerability scanner
        uses: aquasecurity/trivy-action@master
        with:
          scan-type: 'fs'
          scan-ref: '.'
          severity: 'CRITICAL,HIGH'

      - name: Run gosec
        uses: securego/gosec@master
        with:
          args: ./...

  # ============ Build ============
  build:
    name: Build
    runs-on: ubuntu-latest
    needs: [lint, test, security]
    outputs:
      image_tag: ${{ steps.meta.outputs.version }}

    steps:
      - uses: actions/checkout@v4

      - name: Set up Docker Buildx
        uses: docker/setup-buildx-action@v3

      - name: Log in to Registry
        if: github.event_name != 'pull_request'
        uses: docker/login-action@v3
        with:
          registry: ${{ env.REGISTRY }}
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Extract metadata
        id: meta
        uses: docker/metadata-action@v5
        with:
          images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}
          tags: |
            type=ref,event=branch
            type=semver,pattern={{version}}
            type=sha

      - name: Build and push
        uses: docker/build-push-action@v5
        with:
          context: .
          push: ${{ github.event_name != 'pull_request' }}
          tags: ${{ steps.meta.outputs.tags }}
          labels: ${{ steps.meta.outputs.labels }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

  # ============ Deploy to Staging ============
  deploy-staging:
    name: Deploy to Staging
    runs-on: ubuntu-latest
    needs: [build]
    if: github.ref == 'refs/heads/main'
    environment:
      name: staging
      url: https://staging.example.com

    steps:
      - uses: actions/checkout@v4

      - name: Deploy to Kubernetes
        uses: azure/k8s-deploy@v4
        with:
          namespace: staging
          manifests: |
            k8s/staging/
          images: |
            ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:${{ needs.build.outputs.image_tag }}

      - name: Run smoke tests
        run: |
          sleep 30
          curl -f https://staging.example.com/health

  # ============ Deploy to Production ============
  deploy-production:
    name: Deploy to Production
    runs-on: ubuntu-latest
    needs: [build, deploy-staging]
    if: github.event_name == 'release'
    environment:
      name: production
      url: https://example.com

    steps:
      - uses: actions/checkout@v4

      - name: Deploy to Kubernetes
        uses: azure/k8s-deploy@v4
        with:
          namespace: production
          manifests: |
            k8s/production/
          images: |
            ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}:${{ github.event.release.tag_name }}
          strategy: canary
          percentage: 20

      - name: Verify deployment
        run: |
          kubectl rollout status deployment/myapp -n production --timeout=5m
```

### Matrix builds

```yaml
jobs:
  test:
    strategy:
      matrix:
        go-version: ['1.21', '1.22']
        os: [ubuntu-latest, macos-latest]
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: ${{ matrix.go-version }}
      - run: go test ./...
```

### Secrets и Environments

```yaml
jobs:
  deploy:
    environment:
      name: production
      url: https://example.com
    steps:
      - name: Deploy
        env:
          API_KEY: ${{ secrets.API_KEY }}
          DATABASE_URL: ${{ secrets.DATABASE_URL }}
        run: ./deploy.sh
```

---

## GitLab CI

```yaml
# .gitlab-ci.yml
stages:
  - lint
  - test
  - build
  - deploy

variables:
  GO_VERSION: "1.22"
  DOCKER_IMAGE: $CI_REGISTRY_IMAGE

# Кэширование
.go-cache: &go-cache
  cache:
    key: ${CI_COMMIT_REF_SLUG}
    paths:
      - .go/pkg/mod/

lint:
  stage: lint
  image: golangci/golangci-lint:latest
  script:
    - golangci-lint run
  <<: *go-cache

test:
  stage: test
  image: golang:${GO_VERSION}
  services:
    - postgres:16-alpine
  variables:
    POSTGRES_DB: testdb
    POSTGRES_USER: test
    POSTGRES_PASSWORD: test
    DATABASE_URL: postgres://test:test@postgres:5432/testdb?sslmode=disable
  script:
    - go test -v -race -coverprofile=coverage.out ./...
    - go test -v -tags=integration ./...
  coverage: '/coverage: \d+.\d+% of statements/'
  artifacts:
    reports:
      coverage_report:
        coverage_format: cobertura
        path: coverage.xml
  <<: *go-cache

build:
  stage: build
  image: docker:24
  services:
    - docker:24-dind
  before_script:
    - docker login -u $CI_REGISTRY_USER -p $CI_REGISTRY_PASSWORD $CI_REGISTRY
  script:
    - docker build -t $DOCKER_IMAGE:$CI_COMMIT_SHA .
    - docker push $DOCKER_IMAGE:$CI_COMMIT_SHA
    - |
      if [ "$CI_COMMIT_TAG" ]; then
        docker tag $DOCKER_IMAGE:$CI_COMMIT_SHA $DOCKER_IMAGE:$CI_COMMIT_TAG
        docker push $DOCKER_IMAGE:$CI_COMMIT_TAG
      fi
  only:
    - main
    - tags

deploy-staging:
  stage: deploy
  image: bitnami/kubectl:latest
  script:
    - kubectl set image deployment/myapp myapp=$DOCKER_IMAGE:$CI_COMMIT_SHA -n staging
    - kubectl rollout status deployment/myapp -n staging --timeout=5m
  environment:
    name: staging
    url: https://staging.example.com
  only:
    - main

deploy-production:
  stage: deploy
  image: bitnami/kubectl:latest
  script:
    - kubectl set image deployment/myapp myapp=$DOCKER_IMAGE:$CI_COMMIT_TAG -n production
    - kubectl rollout status deployment/myapp -n production --timeout=5m
  environment:
    name: production
    url: https://example.com
  when: manual
  only:
    - tags
```

---

## ArgoCD (GitOps)

### Application

```yaml
# argocd/application.yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: myapp
  namespace: argocd
spec:
  project: default
  source:
    repoURL: https://github.com/myorg/myapp-config.git
    targetRevision: HEAD
    path: k8s/production
  destination:
    server: https://kubernetes.default.svc
    namespace: production
  syncPolicy:
    automated:
      prune: true
      selfHeal: true
    syncOptions:
      - CreateNamespace=true
    retry:
      limit: 5
      backoff:
        duration: 5s
        factor: 2
        maxDuration: 3m
```

### Kustomize с ArgoCD

```yaml
# k8s/base/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

resources:
  - deployment.yaml
  - service.yaml
  - configmap.yaml

# k8s/overlays/production/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization

resources:
  - ../../base

namespace: production

images:
  - name: myapp
    newName: ghcr.io/myorg/myapp
    newTag: v1.2.3

replicas:
  - name: myapp
    count: 5

patchesStrategicMerge:
  - resources-patch.yaml
```

### GitOps Workflow

```
┌─────────────────────────────────────────────────────────────────────┐
│                        GitOps Workflow                               │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  Developer          CI Pipeline           Config Repo      ArgoCD   │
│      │                   │                     │              │     │
│      │──push code───────▶│                     │              │     │
│      │                   │──build & test──────▶│              │     │
│      │                   │──push image────────▶│              │     │
│      │                   │──update manifest───▶│              │     │
│      │                   │                     │──sync───────▶│     │
│      │                   │                     │              │     │
│      │                   │                     │◀──reconcile──│     │
│      │                   │                     │              │     │
│      │◀──────────────────notification──────────┼──────────────│     │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Релизы и версионирование

### Semantic Versioning

```
MAJOR.MINOR.PATCH

1.0.0 → 1.0.1 (patch: bug fixes)
1.0.1 → 1.1.0 (minor: new features, backward compatible)
1.1.0 → 2.0.0 (major: breaking changes)
```

### GoReleaser

```yaml
# .goreleaser.yml
version: 1

before:
  hooks:
    - go mod tidy

builds:
  - env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w
      - -X main.Version={{.Version}}
      - -X main.Commit={{.Commit}}
      - -X main.Date={{.Date}}

archives:
  - format: tar.gz
    name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"
    format_overrides:
      - goos: windows
        format: zip

dockers:
  - image_templates:
      - "ghcr.io/myorg/myapp:{{ .Version }}"
      - "ghcr.io/myorg/myapp:latest"
    dockerfile: Dockerfile
    build_flag_templates:
      - "--label=org.opencontainers.image.version={{.Version}}"

changelog:
  sort: asc
  filters:
    exclude:
      - '^docs:'
      - '^test:'
      - '^chore:'
```

### Release workflow

```yaml
# .github/workflows/release.yml
name: Release

on:
  push:
    tags:
      - 'v*'

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0

      - uses: actions/setup-go@v5
        with:
          go-version: '1.22'

      - name: Run GoReleaser
        uses: goreleaser/goreleaser-action@v5
        with:
          version: latest
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

---

## Стратегии деплоя

### Rolling Update

```yaml
# Постепенная замена
strategy:
  type: RollingUpdate
  rollingUpdate:
    maxSurge: 25%
    maxUnavailable: 0
```

### Blue-Green

```yaml
# CI/CD переключает Service selector
- name: Deploy Green
  run: kubectl apply -f k8s/green/

- name: Switch traffic
  run: |
    kubectl patch service myapp -p '{"spec":{"selector":{"version":"green"}}}'

- name: Verify
  run: curl -f https://example.com/health

- name: Cleanup Blue
  run: kubectl delete -f k8s/blue/
```

### Canary

```yaml
# Постепенное увеличение трафика
- name: Deploy Canary (10%)
  run: |
    kubectl apply -f k8s/canary/
    kubectl scale deployment myapp-canary --replicas=1
    kubectl scale deployment myapp-stable --replicas=9

- name: Monitor metrics
  run: ./scripts/check-error-rate.sh

- name: Increase to 50%
  run: |
    kubectl scale deployment myapp-canary --replicas=5
    kubectl scale deployment myapp-stable --replicas=5

- name: Full rollout
  run: |
    kubectl set image deployment/myapp-stable myapp=myapp:new
    kubectl delete deployment myapp-canary
```

### Feature Flags

```go
// Деплой кода без активации функционала
if featureFlags.IsEnabled("new-checkout") {
    return newCheckoutHandler(w, r)
}
return oldCheckoutHandler(w, r)
```

---

## Мониторинг деплоя

### Deployment verification

```yaml
- name: Verify deployment
  run: |
    # Ждём rollout
    kubectl rollout status deployment/myapp --timeout=5m
    
    # Проверяем health
    for i in {1..10}; do
      if curl -sf https://example.com/health; then
        echo "Health check passed"
        exit 0
      fi
      sleep 10
    done
    echo "Health check failed"
    exit 1

- name: Rollback on failure
  if: failure()
  run: kubectl rollout undo deployment/myapp
```

### Slack notifications

```yaml
- name: Notify Slack
  if: always()
  uses: 8398a7/action-slack@v3
  with:
    status: ${{ job.status }}
    fields: repo,message,commit,author,action,eventName,ref,workflow
  env:
    SLACK_WEBHOOK_URL: ${{ secrets.SLACK_WEBHOOK }}
```

---

## Вопросы на собеседовании

### Базовые

1. **Что такое CI/CD?**
   - CI: автоматическая сборка и тестирование при каждом commit
   - CD (Delivery): автоматическая подготовка к релизу
   - CD (Deployment): автоматический деплой в production

2. **Зачем нужен CI/CD?**
   - Быстрая обратная связь
   - Раннее обнаружение ошибок
   - Автоматизация рутины
   - Консистентные деплои
   - Уменьшение человеческих ошибок

3. **Что должно быть в CI pipeline?**
   - Lint (статический анализ)
   - Unit tests
   - Integration tests
   - Security scan
   - Build
   - Artifact upload

4. **Что такое artifact?**
   - Результат сборки (бинарник, Docker image)
   - Хранится в registry/storage
   - Версионируется

5. **Как управлять секретами в CI/CD?**
   - Secrets в CI системе (GitHub Secrets)
   - External secrets (Vault, AWS Secrets Manager)
   - Никогда в коде или логах

### Продвинутые

6. **Что такое GitOps?**
   - Git как единственный источник истины
   - Декларативная инфраструктура
   - Автоматическая синхронизация
   - Pull-based deployment (ArgoCD, Flux)

7. **Разница между push и pull deployment?**
   - Push: CI пушит в кластер (kubectl apply)
   - Pull: Оператор в кластере следит за Git (ArgoCD)
   - Pull безопаснее (не нужен доступ к кластеру из CI)

8. **Как реализовать zero-downtime deployment?**
   - Rolling update с правильными настройками
   - Health checks (readiness probe)
   - Graceful shutdown
   - Database migrations без breaking changes

9. **Что такое Canary deployment?**
   - Постепенный rollout на часть трафика
   - Мониторинг метрик
   - Автоматический rollback при проблемах
   - Безопаснее чем big bang

10. **Как организовать rollback?**
    - kubectl rollout undo
    - Helm rollback
    - GitOps: revert commit
    - Хранить предыдущие версии artifacts

11. **Что такое trunk-based development?**
    - Все работают в main branch
    - Короткоживущие feature branches
    - Частые мелкие commits
    - Feature flags для незавершённого кода

12. **Как тестировать в CI без внешних зависимостей?**
    - Docker services (postgres, redis)
    - Testcontainers
    - Mocks для внешних API
    - In-memory implementations

13. **Что такое pipeline as code?**
    - Pipeline описан в файле (YAML)
    - Версионируется вместе с кодом
    - Code review для изменений pipeline
    - Воспроизводимость

14. **Как ускорить CI pipeline?**
    - Кэширование зависимостей
    - Параллельные jobs
    - Incremental builds
    - Оптимизация Docker layers
    - Выборочный запуск тестов

15. **Что такое environment promotion?**
    - dev → staging → production
    - Один и тот же artifact
    - Разная конфигурация
    - Manual approval для production

16. **Как обеспечить безопасность CI/CD?**
    - Минимальные права для CI
    - Secrets management
    - Security scanning (SAST, DAST, SCA)
    - Signed commits и images
    - Audit logs

17. **Что такое Infrastructure as Code?**
    - Инфраструктура описана кодом (Terraform, Pulumi)
    - Версионирование
    - Code review
    - Автоматическое применение

18. **Как организовать multi-environment deployment?**
    - Kustomize overlays
    - Helm values per environment
    - Отдельные branches/repos для конфигов
    - Environment-specific secrets

19. **Что такое deployment frequency?**
    - DORA metric
    - Как часто деплоим в production
    - Elite: несколько раз в день
    - Показатель зрелости DevOps

20. **Как измерить качество CI/CD?**
    - Deployment frequency
    - Lead time for changes
    - Change failure rate
    - Mean time to recovery (MTTR)
