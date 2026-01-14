# Kubernetes для Go разработчика

## Архитектура Kubernetes

```
┌─────────────────────────────────────────────────────────────────────┐
│                        Kubernetes Cluster                            │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌─────────────────────────────────────────────────────────────┐    │
│  │                     Control Plane                            │    │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌───────────────┐   │    │
│  │  │   API    │ │  etcd    │ │Scheduler │ │  Controller   │   │    │
│  │  │  Server  │ │          │ │          │ │   Manager     │   │    │
│  │  └──────────┘ └──────────┘ └──────────┘ └───────────────┘   │    │
│  └─────────────────────────────────────────────────────────────┘    │
│                              │                                       │
│  ┌───────────────────────────┼───────────────────────────────────┐  │
│  │                     Worker Nodes                               │  │
│  │  ┌─────────────────────┐  │  ┌─────────────────────┐          │  │
│  │  │      Node 1         │  │  │      Node 2         │          │  │
│  │  │  ┌───────┐ ┌─────┐  │  │  │  ┌───────┐ ┌─────┐  │          │  │
│  │  │  │kubelet│ │kube-│  │  │  │  │kubelet│ │kube-│  │          │  │
│  │  │  │       │ │proxy│  │  │  │  │       │ │proxy│  │          │  │
│  │  │  └───────┘ └─────┘  │  │  │  └───────┘ └─────┘  │          │  │
│  │  │  ┌─────┐ ┌─────┐    │  │  │  ┌─────┐ ┌─────┐    │          │  │
│  │  │  │ Pod │ │ Pod │    │  │  │  │ Pod │ │ Pod │    │          │  │
│  │  │  └─────┘ └─────┘    │  │  │  └─────┘ └─────┘    │          │  │
│  │  └─────────────────────┘  │  └─────────────────────┘          │  │
│  └───────────────────────────┴───────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
```

## Основные компоненты

| Компонент | Описание |
|-----------|----------|
| **Control Plane** | |
| API Server | Точка входа для всех операций |
| etcd | Распределённое хранилище состояния |
| Scheduler | Распределяет Pods по Nodes |
| Controller Manager | Управляет контроллерами (ReplicaSet, Deployment, etc.) |
| **Worker Node** | |
| kubelet | Агент на каждой ноде, управляет Pods |
| kube-proxy | Сетевой прокси, реализует Services |
| Container Runtime | Docker, containerd, CRI-O |

---

## Основные ресурсы

### Pod

Минимальная единица деплоя. Один или несколько контейнеров.

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: myapp
  labels:
    app: myapp
spec:
  containers:
    - name: myapp
      image: myapp:1.0.0
      ports:
        - containerPort: 8080
      resources:
        requests:
          memory: "64Mi"
          cpu: "250m"
        limits:
          memory: "128Mi"
          cpu: "500m"
      livenessProbe:
        httpGet:
          path: /health
          port: 8080
        initialDelaySeconds: 5
        periodSeconds: 10
      readinessProbe:
        httpGet:
          path: /ready
          port: 8080
        initialDelaySeconds: 5
        periodSeconds: 5
```

### Deployment

Управляет ReplicaSet и обеспечивает декларативные обновления.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: myapp
  labels:
    app: myapp
spec:
  replicas: 3
  selector:
    matchLabels:
      app: myapp
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  template:
    metadata:
      labels:
        app: myapp
    spec:
      containers:
        - name: myapp
          image: myapp:1.0.0
          ports:
            - containerPort: 8080
          env:
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: myapp-secrets
                  key: database-url
            - name: LOG_LEVEL
              valueFrom:
                configMapKeyRef:
                  name: myapp-config
                  key: log-level
          resources:
            requests:
              memory: "128Mi"
              cpu: "100m"
            limits:
              memory: "256Mi"
              cpu: "500m"
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 15
          readinessProbe:
            httpGet:
              path: /ready
              port: 8080
            initialDelaySeconds: 5
            periodSeconds: 5
```

### Service

Абстракция для доступа к Pods.

```yaml
# ClusterIP (внутренний)
apiVersion: v1
kind: Service
metadata:
  name: myapp
spec:
  type: ClusterIP
  selector:
    app: myapp
  ports:
    - port: 80
      targetPort: 8080

---
# NodePort (внешний через порт ноды)
apiVersion: v1
kind: Service
metadata:
  name: myapp-nodeport
spec:
  type: NodePort
  selector:
    app: myapp
  ports:
    - port: 80
      targetPort: 8080
      nodePort: 30080

---
# LoadBalancer (внешний через cloud LB)
apiVersion: v1
kind: Service
metadata:
  name: myapp-lb
spec:
  type: LoadBalancer
  selector:
    app: myapp
  ports:
    - port: 80
      targetPort: 8080
```

### Ingress

HTTP(S) маршрутизация.

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: myapp-ingress
  annotations:
    nginx.ingress.kubernetes.io/rewrite-target: /
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  ingressClassName: nginx
  tls:
    - hosts:
        - myapp.example.com
      secretName: myapp-tls
  rules:
    - host: myapp.example.com
      http:
        paths:
          - path: /api
            pathType: Prefix
            backend:
              service:
                name: myapp
                port:
                  number: 80
          - path: /
            pathType: Prefix
            backend:
              service:
                name: frontend
                port:
                  number: 80
```

### ConfigMap и Secret

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: myapp-config
data:
  log-level: "info"
  max-connections: "100"
  config.yaml: |
    server:
      port: 8080
    features:
      cache: true

---
apiVersion: v1
kind: Secret
metadata:
  name: myapp-secrets
type: Opaque
stringData:
  database-url: "postgres://user:pass@db:5432/myapp"
  api-key: "secret-key-here"
```

### Использование в Pod

```yaml
spec:
  containers:
    - name: myapp
      # Как environment variables
      env:
        - name: LOG_LEVEL
          valueFrom:
            configMapKeyRef:
              name: myapp-config
              key: log-level
        - name: DB_URL
          valueFrom:
            secretKeyRef:
              name: myapp-secrets
              key: database-url
      # Как файлы
      volumeMounts:
        - name: config
          mountPath: /etc/config
        - name: secrets
          mountPath: /etc/secrets
          readOnly: true
  volumes:
    - name: config
      configMap:
        name: myapp-config
    - name: secrets
      secret:
        secretName: myapp-secrets
```

---

## Horizontal Pod Autoscaler (HPA)

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: myapp-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: myapp
  minReplicas: 2
  maxReplicas: 10
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 70
    - type: Resource
      resource:
        name: memory
        target:
          type: Utilization
          averageUtilization: 80
  behavior:
    scaleDown:
      stabilizationWindowSeconds: 300
      policies:
        - type: Percent
          value: 10
          periodSeconds: 60
    scaleUp:
      stabilizationWindowSeconds: 0
      policies:
        - type: Percent
          value: 100
          periodSeconds: 15
```

---

## Стратегии деплоя

### Rolling Update (по умолчанию)

```yaml
spec:
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 25%        # Сколько новых Pods сверх replicas
      maxUnavailable: 25%  # Сколько Pods может быть недоступно
```

```
Replicas: 4

Step 1: [Old][Old][Old][Old]
Step 2: [Old][Old][Old][New] ← maxSurge: 1
Step 3: [Old][Old][New][New]
Step 4: [Old][New][New][New]
Step 5: [New][New][New][New]
```

### Blue-Green Deployment

```yaml
# Blue (текущая версия)
apiVersion: apps/v1
kind: Deployment
metadata:
  name: myapp-blue
spec:
  replicas: 3
  selector:
    matchLabels:
      app: myapp
      version: blue
  template:
    metadata:
      labels:
        app: myapp
        version: blue
    spec:
      containers:
        - name: myapp
          image: myapp:1.0.0

---
# Green (новая версия)
apiVersion: apps/v1
kind: Deployment
metadata:
  name: myapp-green
spec:
  replicas: 3
  selector:
    matchLabels:
      app: myapp
      version: green
  template:
    metadata:
      labels:
        app: myapp
        version: green
    spec:
      containers:
        - name: myapp
          image: myapp:2.0.0

---
# Service переключается между версиями
apiVersion: v1
kind: Service
metadata:
  name: myapp
spec:
  selector:
    app: myapp
    version: blue  # Переключить на green для деплоя
  ports:
    - port: 80
      targetPort: 8080
```

### Canary Deployment

```yaml
# Stable (90% трафика)
apiVersion: apps/v1
kind: Deployment
metadata:
  name: myapp-stable
spec:
  replicas: 9
  selector:
    matchLabels:
      app: myapp
      track: stable

---
# Canary (10% трафика)
apiVersion: apps/v1
kind: Deployment
metadata:
  name: myapp-canary
spec:
  replicas: 1
  selector:
    matchLabels:
      app: myapp
      track: canary
  template:
    spec:
      containers:
        - name: myapp
          image: myapp:2.0.0  # Новая версия

---
# Service направляет на оба
apiVersion: v1
kind: Service
metadata:
  name: myapp
spec:
  selector:
    app: myapp  # Без track - идёт на оба
  ports:
    - port: 80
```

---

## Probes

```yaml
spec:
  containers:
    - name: myapp
      # Liveness: приложение живо? Если нет - перезапуск
      livenessProbe:
        httpGet:
          path: /health
          port: 8080
        initialDelaySeconds: 15
        periodSeconds: 20
        timeoutSeconds: 5
        failureThreshold: 3

      # Readiness: готово принимать трафик? Если нет - убрать из Service
      readinessProbe:
        httpGet:
          path: /ready
          port: 8080
        initialDelaySeconds: 5
        periodSeconds: 10
        successThreshold: 1
        failureThreshold: 3

      # Startup: для медленно стартующих приложений
      startupProbe:
        httpGet:
          path: /health
          port: 8080
        failureThreshold: 30
        periodSeconds: 10
```

### Типы проверок

```yaml
# HTTP
httpGet:
  path: /health
  port: 8080
  httpHeaders:
    - name: Custom-Header
      value: value

# TCP
tcpSocket:
  port: 8080

# Command
exec:
  command:
    - cat
    - /tmp/healthy

# gRPC (K8s 1.24+)
grpc:
  port: 50051
```

---

## Resource Management

```yaml
spec:
  containers:
    - name: myapp
      resources:
        # Гарантированные ресурсы
        requests:
          memory: "128Mi"
          cpu: "100m"      # 0.1 CPU
        # Максимальные ресурсы
        limits:
          memory: "256Mi"
          cpu: "500m"      # 0.5 CPU
```

### QoS Classes

| Class | Условие | Приоритет |
|-------|---------|-----------|
| Guaranteed | requests = limits для всех контейнеров | Высший |
| Burstable | requests < limits | Средний |
| BestEffort | Нет requests и limits | Низший (первый на eviction) |

### LimitRange

```yaml
apiVersion: v1
kind: LimitRange
metadata:
  name: default-limits
spec:
  limits:
    - default:
        memory: "256Mi"
        cpu: "500m"
      defaultRequest:
        memory: "128Mi"
        cpu: "100m"
      type: Container
```

### ResourceQuota

```yaml
apiVersion: v1
kind: ResourceQuota
metadata:
  name: namespace-quota
spec:
  hard:
    requests.cpu: "10"
    requests.memory: "20Gi"
    limits.cpu: "20"
    limits.memory: "40Gi"
    pods: "50"
```

---

## Helm

### Chart структура

```
myapp/
├── Chart.yaml
├── values.yaml
├── templates/
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── ingress.yaml
│   ├── configmap.yaml
│   ├── secret.yaml
│   └── _helpers.tpl
└── charts/           # Зависимости
```

### Chart.yaml

```yaml
apiVersion: v2
name: myapp
description: My Go application
version: 1.0.0
appVersion: "1.0.0"
dependencies:
  - name: postgresql
    version: "12.x.x"
    repository: "https://charts.bitnami.com/bitnami"
    condition: postgresql.enabled
```

### values.yaml

```yaml
replicaCount: 3

image:
  repository: myapp
  tag: "1.0.0"
  pullPolicy: IfNotPresent

service:
  type: ClusterIP
  port: 80

ingress:
  enabled: true
  host: myapp.example.com
  tls: true

resources:
  requests:
    memory: "128Mi"
    cpu: "100m"
  limits:
    memory: "256Mi"
    cpu: "500m"

postgresql:
  enabled: true
  auth:
    database: myapp
```

### templates/deployment.yaml

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "myapp.fullname" . }}
  labels:
    {{- include "myapp.labels" . | nindent 4 }}
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      {{- include "myapp.selectorLabels" . | nindent 6 }}
  template:
    metadata:
      labels:
        {{- include "myapp.selectorLabels" . | nindent 8 }}
    spec:
      containers:
        - name: {{ .Chart.Name }}
          image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
          imagePullPolicy: {{ .Values.image.pullPolicy }}
          ports:
            - containerPort: 8080
          resources:
            {{- toYaml .Values.resources | nindent 12 }}
```

### Команды Helm

```bash
# Установка
helm install myapp ./myapp
helm install myapp ./myapp -f values-prod.yaml
helm install myapp ./myapp --set replicaCount=5

# Обновление
helm upgrade myapp ./myapp
helm upgrade myapp ./myapp --set image.tag=2.0.0

# Откат
helm rollback myapp 1

# Удаление
helm uninstall myapp

# Отладка
helm template myapp ./myapp
helm install myapp ./myapp --dry-run --debug
```

---

## kubectl команды

```bash
# Информация
kubectl get pods
kubectl get pods -o wide
kubectl get all -n myapp
kubectl describe pod myapp-xxx
kubectl logs myapp-xxx
kubectl logs -f myapp-xxx --tail=100

# Отладка
kubectl exec -it myapp-xxx -- /bin/sh
kubectl port-forward myapp-xxx 8080:8080
kubectl top pods

# Управление
kubectl apply -f deployment.yaml
kubectl delete -f deployment.yaml
kubectl scale deployment myapp --replicas=5
kubectl rollout status deployment/myapp
kubectl rollout history deployment/myapp
kubectl rollout undo deployment/myapp
kubectl rollout undo deployment/myapp --to-revision=2

# Контекст
kubectl config get-contexts
kubectl config use-context prod-cluster
```

---

## Вопросы на собеседовании

### Базовые

1. **Что такое Kubernetes и зачем он нужен?**
   - Платформа оркестрации контейнеров
   - Автоматизация деплоя, масштабирования, управления
   - Самовосстановление, load balancing, service discovery

2. **Что такое Pod?**
   - Минимальная единица деплоя
   - Один или несколько контейнеров
   - Общий network namespace и volumes
   - Эфемерный (может быть пересоздан)

3. **Разница между Deployment и Pod?**
   - Pod: единичный экземпляр
   - Deployment: управляет ReplicaSet, обеспечивает desired state
   - Deployment для production, Pod для отладки

4. **Типы Services?**
   - ClusterIP: внутренний (по умолчанию)
   - NodePort: внешний через порт ноды
   - LoadBalancer: внешний через cloud LB
   - ExternalName: DNS alias

5. **Что такое Ingress?**
   - HTTP(S) маршрутизация
   - Терминация TLS
   - Virtual hosting
   - Требует Ingress Controller (nginx, traefik)

### Продвинутые

6. **Разница между liveness и readiness probes?**
   - Liveness: приложение живо? Нет → перезапуск
   - Readiness: готово к трафику? Нет → убрать из Service
   - Startup: для медленного старта

7. **Как работает Rolling Update?**
   - Постепенная замена старых Pods новыми
   - maxSurge: сколько новых сверх replicas
   - maxUnavailable: сколько может быть недоступно
   - Zero-downtime при правильной настройке

8. **Что такое HPA?**
   - Horizontal Pod Autoscaler
   - Автоматическое масштабирование по метрикам
   - CPU, memory, custom metrics

9. **Как управлять конфигурацией?**
   - ConfigMap: некритичные данные
   - Secret: чувствительные данные (base64)
   - Монтирование как файлы или env vars

10. **Что такое Namespace?**
    - Логическое разделение кластера
    - Изоляция ресурсов
    - Resource quotas per namespace

11. **Как работает Service Discovery?**
    - DNS: service-name.namespace.svc.cluster.local
    - Environment variables
    - kube-proxy направляет трафик

12. **Что такое StatefulSet?**
    - Для stateful приложений (БД)
    - Стабильные имена Pods (myapp-0, myapp-1)
    - Persistent storage
    - Ordered deployment/scaling

13. **Как обеспечить High Availability?**
    - Несколько replicas
    - Pod Anti-Affinity (разные ноды)
    - PodDisruptionBudget
    - Multi-zone deployment

14. **Что такое PodDisruptionBudget?**
    - Гарантия минимального количества Pods
    - Защита при voluntary disruptions
    - minAvailable или maxUnavailable

15. **Как организовать secrets management?**
    - Kubernetes Secrets (базовый)
    - External Secrets Operator
    - HashiCorp Vault
    - Sealed Secrets

16. **Что такое Network Policies?**
    - Firewall для Pods
    - Ingress/Egress правила
    - Требует CNI с поддержкой (Calico, Cilium)

17. **Как отлаживать проблемы в K8s?**
    - kubectl describe pod
    - kubectl logs
    - kubectl exec
    - Events (kubectl get events)
    - Metrics (kubectl top)

18. **Blue-Green vs Canary deployment?**
    - Blue-Green: мгновенное переключение 100%
    - Canary: постепенное увеличение трафика
    - Blue-Green проще, Canary безопаснее

19. **Что такое Operator?**
    - Custom controller для управления приложением
    - Автоматизация операционных задач
    - CRD + Controller

20. **Как работает scheduling?**
    - Scheduler выбирает ноду для Pod
    - Учитывает: resources, affinity, taints/tolerations
    - nodeSelector, nodeAffinity для контроля
