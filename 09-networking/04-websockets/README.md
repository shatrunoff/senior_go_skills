# WebSockets

## Что такое WebSocket

Протокол для двунаправленной связи поверх одного TCP соединения. В отличие от HTTP:
- Постоянное соединение
- Сервер может отправлять данные без запроса клиента
- Низкий overhead (2-14 байт на фрейм vs HTTP заголовки)

## Handshake

WebSocket начинается как HTTP запрос с Upgrade:

```
GET /chat HTTP/1.1
Host: example.com
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==
Sec-WebSocket-Version: 13
```

Ответ сервера:
```
HTTP/1.1 101 Switching Protocols
Upgrade: websocket
Connection: Upgrade
Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=
```

После этого соединение переключается на WebSocket протокол.

## Фреймы

WebSocket передаёт данные фреймами:
- **Text frame** — UTF-8 текст
- **Binary frame** — бинарные данные
- **Ping/Pong** — keep-alive
- **Close** — закрытие соединения

## WebSocket vs Альтернативы

### HTTP Polling
Клиент периодически опрашивает сервер.
- Простая реализация
- Высокий overhead
- Задержка = интервал polling

### Long Polling
Сервер держит запрос открытым до появления данных.
- Меньше запросов чем polling
- Всё ещё HTTP overhead
- Сложнее масштабировать

### Server-Sent Events (SSE)
Однонаправленный поток от сервера к клиенту.
- Простой (обычный HTTP)
- Автоматическое переподключение
- Только текст
- Только server → client

### WebSocket
- Двунаправленный
- Низкий overhead
- Бинарные данные
- Сложнее (отдельный протокол)

| Критерий | Polling | Long Polling | SSE | WebSocket |
|----------|---------|--------------|-----|-----------|
| Направление | Client→Server | Client→Server | Server→Client | Оба |
| Latency | Высокая | Средняя | Низкая | Низкая |
| Overhead | Высокий | Средний | Низкий | Низкий |
| Сложность | Простой | Средняя | Простой | Сложный |

## Use Cases

### Подходит для WebSocket
- Чаты, мессенджеры
- Real-time игры
- Collaborative editing (Google Docs)
- Live notifications
- Trading platforms
- Live sports scores

### Не нужен WebSocket
- Редкие обновления (используй polling)
- Только server→client (используй SSE)
- Простые уведомления (используй push notifications)

## Масштабирование

### Проблема
WebSocket — stateful соединение. При нескольких серверах:
- Клиент подключен к Server A
- Сообщение приходит на Server B
- Как доставить?

### Решения

**Sticky Sessions**
Load balancer направляет клиента всегда на один сервер.
- Просто
- Неравномерная нагрузка
- Проблемы при падении сервера

**Pub/Sub (Redis, Kafka)**
Серверы подписаны на общий канал.
```
Client A ←→ Server 1 ←→ Redis ←→ Server 2 ←→ Client B
```
- Масштабируется
- Дополнительная инфраструктура

**Dedicated WebSocket Service**
Отдельный сервис только для WebSocket.
- Специализированное масштабирование
- Сложнее архитектура

## Типовые вопросы

### Q: Как работает WebSocket handshake?
**A:** Начинается как HTTP GET с заголовками Upgrade: websocket. Сервер отвечает 101 Switching Protocols. После этого соединение переключается на WebSocket протокол. Sec-WebSocket-Key/Accept для защиты от cache poisoning.

### Q: Разница между WebSocket и HTTP/2 Server Push?
**A:** HTTP/2 Push — сервер отправляет ресурсы до запроса клиента (CSS, JS). Одноразово, для оптимизации загрузки. WebSocket — постоянное двунаправленное соединение для real-time коммуникации.

### Q: Как обнаружить разрыв WebSocket соединения?
**A:** Ping/Pong фреймы. Сервер периодически отправляет Ping, клиент отвечает Pong. Если Pong не получен — соединение мёртво. Также TCP keepalive на уровне сокета.

### Q: Как масштабировать WebSocket?
**A:** Sticky sessions (просто, но ограничено) или Pub/Sub через Redis/Kafka (серверы обмениваются сообщениями). Для broadcast — каждый сервер получает сообщение и рассылает своим клиентам.

### Q: WebSocket через load balancer — какие проблемы?
**A:** 
1. Таймауты — LB может закрыть idle соединение (нужен ping/pong)
2. Sticky sessions — нужны для stateful соединений
3. HTTP/2 — некоторые LB не поддерживают WebSocket upgrade

### Q: Когда использовать SSE вместо WebSocket?
**A:** Когда нужен только server→client поток. SSE проще (обычный HTTP), автоматическое переподключение, работает через HTTP/2. WebSocket нужен для двунаправленной связи.

### Q: Как обрабатывать переподключение?
**A:** Клиент должен: 1) обнаружить разрыв (onerror, onclose), 2) переподключиться с exponential backoff, 3) восстановить состояние (запросить пропущенные сообщения по ID/timestamp).

## Лучшие практики

1. **Ping/Pong** — для обнаружения мёртвых соединений
2. **Heartbeat** — периодические сообщения для keep-alive через прокси
3. **Reconnection** — автоматическое переподключение с backoff
4. **Message acknowledgment** — подтверждение важных сообщений
5. **Graceful close** — отправка Close frame перед закрытием
6. **Rate limiting** — защита от flood
7. **Authentication** — при handshake или первым сообщением
