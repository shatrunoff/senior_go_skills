# DevOps для Go разработчика

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [Docker](./01-docker/) | Контейнеризация Go приложений |
| 2 | [Kubernetes](./02-kubernetes/) | Оркестрация, деплой, масштабирование |
| 3 | [CI/CD](./03-cicd/) | Пайплайны, автоматизация, GitOps |

---

## DevOps Lifecycle

```
┌─────────────────────────────────────────────────────────────────────┐
│                        DevOps Infinity Loop                          │
│                                                                      │
│         PLAN ──▶ CODE ──▶ BUILD ──▶ TEST                            │
│           ▲                            │                             │
│           │                            ▼                             │
│        MONITOR ◀── OPERATE ◀── DEPLOY ◀── RELEASE                   │
│                                                                      │
│   ┌─────────────────────┐    ┌─────────────────────┐                │
│   │    Development      │    │     Operations      │                │
│   │  • Plan, Code       │    │  • Deploy, Operate  │                │
│   │  • Build, Test      │    │  • Monitor          │                │
│   └─────────────────────┘    └─────────────────────┘                │
└─────────────────────────────────────────────────────────────────────┘
```

## Ключевые концепции

| Концепция | Описание |
|-----------|----------|
| Containers | Изолированные окружения для приложений |
| Orchestration | Управление множеством контейнеров |
| CI (Continuous Integration) | Автоматическая сборка и тестирование |
| CD (Continuous Delivery) | Автоматический деплой в staging |
| CD (Continuous Deployment) | Автоматический деплой в production |
| IaC (Infrastructure as Code) | Инфраструктура описана кодом |
| GitOps | Git как источник истины для инфраструктуры |

## Инструменты

| Категория | Инструменты |
|-----------|-------------|
| Containers | Docker, Podman, containerd |
| Orchestration | Kubernetes, Docker Swarm, Nomad |
| CI/CD | GitHub Actions, GitLab CI, Jenkins, ArgoCD |
| Registry | Docker Hub, ECR, GCR, Harbor |
| IaC | Terraform, Pulumi, CloudFormation |
| Monitoring | Prometheus, Grafana, Datadog |

## Вопросы на собеседовании (общие)

1. Что такое контейнер и чем отличается от VM?
2. Объясните разницу между CI и CD?
3. Что такое GitOps?
4. Как обеспечить zero-downtime deployment?
5. Что такое blue-green и canary deployments?
6. Как управлять секретами в CI/CD?
7. Что такое Infrastructure as Code?
8. Как организовать мониторинг в Kubernetes?
9. Что такое service mesh?
10. Как реализовать rollback при неудачном деплое?
