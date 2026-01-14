# Безопасность в Go

## Содержание

| # | Тема | Описание |
|---|------|----------|
| 1 | [Authentication](./01-authentication/) | JWT, OAuth2, сессии, MFA |
| 2 | [Authorization](./02-authorization/) | RBAC, ABAC, policies |
| 3 | [TLS](./03-tls/) | HTTPS, mTLS, сертификаты |
| 4 | [OWASP](./04-owasp/) | Top 10, защита от атак |
| 5 | [Secrets](./05-secrets/) | Vault, AWS Secrets Manager |
| 6 | [Configuration](./06-configuration/) | Viper, envconfig, 12-factor |

---

## Security Mindset

```
┌─────────────────────────────────────────────────────────────────┐
│                    DEFENSE IN DEPTH                              │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────────────────────────────────────────────────┐    │
│  │                    Network Layer                         │    │
│  │  • Firewall, WAF, DDoS protection                       │    │
│  │  ┌─────────────────────────────────────────────────┐    │    │
│  │  │              Transport Layer                     │    │    │
│  │  │  • TLS 1.3, mTLS, certificate pinning           │    │    │
│  │  │  ┌─────────────────────────────────────────┐    │    │    │
│  │  │  │          Application Layer               │    │    │    │
│  │  │  │  • AuthN, AuthZ, input validation       │    │    │    │
│  │  │  │  ┌─────────────────────────────────┐    │    │    │    │
│  │  │  │  │         Data Layer               │    │    │    │    │
│  │  │  │  │  • Encryption at rest            │    │    │    │    │
│  │  │  │  │  • Secrets management            │    │    │    │    │
│  │  │  │  └─────────────────────────────────┘    │    │    │    │
│  │  │  └─────────────────────────────────────────┘    │    │    │
│  │  └─────────────────────────────────────────────────┘    │    │
│  └─────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
```

## Принципы безопасности

| Принцип | Описание |
|---------|----------|
| Least Privilege | Минимальные необходимые права |
| Defense in Depth | Многоуровневая защита |
| Fail Secure | При ошибке - запрет доступа |
| Zero Trust | Не доверять никому по умолчанию |
| Secure by Default | Безопасная конфигурация из коробки |

## Authentication vs Authorization

```
┌──────────────────────────────────────────────────────────────┐
│                                                              │
│   Authentication (AuthN)        Authorization (AuthZ)        │
│   ─────────────────────        ──────────────────────        │
│   "Кто ты?"                    "Что тебе можно?"             │
│                                                              │
│   • Username/Password          • Roles (RBAC)                │
│   • JWT tokens                 • Permissions                 │
│   • OAuth2/OIDC                • Policies (ABAC)             │
│   • API Keys                   • ACL                         │
│   • Certificates (mTLS)        • Scopes                      │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

## Ключевые библиотеки Go

| Категория | Библиотека | Назначение |
|-----------|------------|------------|
| JWT | `golang-jwt/jwt` | JWT токены |
| OAuth2 | `golang.org/x/oauth2` | OAuth2 клиент |
| Password | `golang.org/x/crypto/bcrypt` | Хеширование паролей |
| Crypto | `crypto/*` | Криптографические примитивы |
| TLS | `crypto/tls` | TLS конфигурация |
| Secrets | `hashicorp/vault/api` | HashiCorp Vault |
| Config | `spf13/viper` | Конфигурация |

## Вопросы на собеседовании

1. Разница между authentication и authorization?
2. Как безопасно хранить пароли?
3. JWT vs Session-based auth - когда что использовать?
4. Что такое mTLS и когда его применять?
5. OWASP Top 10 - какие уязвимости знаете?
6. Как управлять секретами в production?
7. Что такое RBAC и ABAC?
8. Как защититься от SQL injection в Go?
9. Что такое CORS и зачем он нужен?
10. Как реализовать rate limiting?
