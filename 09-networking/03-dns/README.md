# DNS

## Что такое DNS

Domain Name System — распределённая иерархическая система для преобразования доменных имён в IP-адреса.

```
example.com → 93.184.216.34
```

## Иерархия DNS

```
                    . (root)
                    │
        ┌───────────┼───────────┐
        │           │           │
       com         org         net
        │
    ┌───┴───┐
    │       │
 example  google
    │
   www
```

**FQDN** (Fully Qualified Domain Name): `www.example.com.` (с точкой в конце)

## Типы DNS записей

| Тип | Описание | Пример |
|-----|----------|--------|
| A | IPv4 адрес | example.com → 93.184.216.34 |
| AAAA | IPv6 адрес | example.com → 2606:2800:220:1:... |
| CNAME | Алиас на другое имя | www → example.com |
| MX | Mail сервер | example.com → mail.example.com |
| TXT | Текстовая запись | SPF, DKIM, верификация |
| NS | Name server | example.com → ns1.example.com |
| SOA | Start of Authority | Метаданные зоны |
| SRV | Service location | _http._tcp.example.com |
| PTR | Reverse DNS | IP → имя |

## Процесс резолвинга

```
1. Клиент → Recursive Resolver (провайдер/8.8.8.8)
2. Resolver → Root Server (.)
3. Root → "Спроси .com NS"
4. Resolver → .com TLD Server
5. TLD → "Спроси ns1.example.com"
6. Resolver → Authoritative Server (example.com)
7. Authoritative → "93.184.216.34"
8. Resolver → Клиент (+ кэширует)
```

## Кэширование

### TTL (Time To Live)
Время жизни записи в кэше. Устанавливается владельцем домена.

- Высокий TTL (часы/дни): меньше нагрузка, медленнее изменения
- Низкий TTL (минуты): быстрые изменения, больше запросов

### Уровни кэширования
1. Браузер
2. ОС (stub resolver)
3. Recursive resolver (провайдер)
4. Промежуточные серверы

## DNS и безопасность

### DNS Spoofing/Poisoning
Подмена DNS ответов. Жертва получает неправильный IP.

### DNSSEC
Криптографическая подпись DNS записей. Проверка подлинности ответа.

### DNS over HTTPS (DoH)
DNS запросы через HTTPS. Шифрование, приватность, обход блокировок.

### DNS over TLS (DoT)
DNS через TLS на порту 853. Шифрование без HTTP overhead.

## DNS в микросервисах

### Service Discovery
DNS как простой service discovery:
- Kubernetes: `service.namespace.svc.cluster.local`
- Consul: `service.consul`

### SRV записи
```
_http._tcp.api.example.com. 86400 IN SRV 10 60 8080 server1.example.com.
```
Содержит: приоритет, вес, порт, хост.

### Headless Service (Kubernetes)
Возвращает IP всех pods, не виртуальный IP. Для клиентского load balancing (gRPC).

## Типовые вопросы

### Q: Как работает DNS резолвинг?
**A:** Клиент спрашивает recursive resolver. Resolver итеративно опрашивает: root → TLD → authoritative. Каждый уровень указывает на следующий. Результат кэшируется по TTL.

### Q: Разница между A и CNAME записями?
**A:** A — прямое сопоставление имени и IP. CNAME — алиас на другое имя (которое имеет A запись). CNAME нельзя использовать для apex домена (example.com), только для поддоменов.

### Q: Что такое TTL и как его выбрать?
**A:** Time To Live — время кэширования. Высокий (24h): стабильные записи, меньше нагрузка. Низкий (5m): частые изменения, failover. Перед миграцией снижают TTL заранее.

### Q: Как DNS используется для load balancing?
**A:** Round-robin DNS — несколько A записей для одного имени. Простой, но без health checks и sticky sessions. Лучше использовать настоящий load balancer.

### Q: Что такое DNS propagation?
**A:** Распространение изменений DNS по кэшам. Занимает время = максимальный TTL старой записи. Не "распространение", а истечение кэшей.

### Q: Как работает DNS в Kubernetes?
**A:** CoreDNS как cluster DNS. Сервисы доступны по имени: `service.namespace.svc.cluster.local`. Pods: `pod-ip.namespace.pod.cluster.local`. Headless service возвращает IP pods.

### Q: Что такое DNS rebinding attack?
**A:** Атакующий контролирует DNS. Сначала возвращает свой IP (жертва загружает JS), потом меняет на внутренний IP. JS получает доступ к внутренним ресурсам.

### Q: Зачем нужен reverse DNS (PTR)?
**A:** IP → имя. Используется для: верификации email серверов (anti-spam), логирования, security проверок.

## Проблемы и решения

### DNS не резолвится
- Проверь connectivity до DNS сервера
- Проверь /etc/resolv.conf
- Попробуй другой DNS (8.8.8.8, 1.1.1.1)
- dig/nslookup для диагностики

### Медленный DNS
- Используй ближайший resolver
- DNS кэширование на уровне приложения
- Увеличь TTL если возможно

### DNS кэш устарел
- Подожди TTL
- Flush DNS кэш (ОС, браузер)
- Снизь TTL заранее перед изменениями

## Инструменты диагностики

```bash
# Простой запрос
nslookup example.com

# Детальный запрос
dig example.com

# Трассировка резолвинга
dig +trace example.com

# Конкретный DNS сервер
dig @8.8.8.8 example.com

# Reverse DNS
dig -x 93.184.216.34
```
