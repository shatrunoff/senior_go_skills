# HTTP

## Версии HTTP

### HTTP/1.0
- Одно соединение на запрос
- Нет keep-alive по умолчанию
- Нет Host header (один сайт на IP)

### HTTP/1.1
- Persistent connections (keep-alive по умолчанию)
- Pipelining (несколько запросов без ожидания ответов)
- Host header обязателен
- Chunked transfer encoding
- Проблема: Head-of-Line blocking

### HTTP/2
- Бинарный протокол (не текстовый)
- Мультиплексирование (много запросов в одном соединении)
- Server Push
- Header compression (HPACK)
- Приоритизация потоков
- Требует TLS на практике

### HTTP/3
- Основан на QUIC (UDP)
- Нет Head-of-Line blocking на уровне транспорта
- Быстрее установка соединения (0-RTT)
- Встроенное шифрование
- Connection migration (смена IP без разрыва)

## HTTP методы

| Метод | Идемпотентный | Safe | Тело запроса | Описание |
|-------|---------------|------|--------------|----------|
| GET | Да | Да | Нет | Получить ресурс |
| HEAD | Да | Да | Нет | Только заголовки |
| POST | Нет | Нет | Да | Создать ресурс |
| PUT | Да | Нет | Да | Заменить ресурс |
| PATCH | Нет | Нет | Да | Частичное обновление |
| DELETE | Да | Нет | Нет | Удалить ресурс |
| OPTIONS | Да | Да | Нет | Доступные методы |

**Идемпотентный** — повторный вызов даёт тот же результат.
**Safe** — не изменяет состояние сервера.

## HTTP статусы

### 1xx Informational
- 100 Continue — продолжай отправлять тело
- 101 Switching Protocols — переключение на WebSocket

### 2xx Success
- 200 OK — успех
- 201 Created — ресурс создан
- 204 No Content — успех, нет тела

### 3xx Redirection
- 301 Moved Permanently — постоянный редирект
- 302 Found — временный редирект
- 304 Not Modified — использовать кэш

### 4xx Client Error
- 400 Bad Request — неверный запрос
- 401 Unauthorized — требуется аутентификация
- 403 Forbidden — доступ запрещён
- 404 Not Found — не найдено
- 405 Method Not Allowed
- 429 Too Many Requests — rate limit

### 5xx Server Error
- 500 Internal Server Error
- 502 Bad Gateway — ошибка upstream
- 503 Service Unavailable — сервис недоступен
- 504 Gateway Timeout — таймаут upstream

## HTTP Headers

### Request Headers
| Header | Описание |
|--------|----------|
| Host | Имя хоста (обязателен в HTTP/1.1) |
| User-Agent | Информация о клиенте |
| Accept | Допустимые типы ответа |
| Authorization | Данные аутентификации |
| Content-Type | Тип тела запроса |
| Cookie | Куки |

### Response Headers
| Header | Описание |
|--------|----------|
| Content-Type | Тип тела ответа |
| Content-Length | Размер тела |
| Set-Cookie | Установить куку |
| Cache-Control | Директивы кэширования |
| Location | URL для редиректа |

### Кэширование
| Header | Описание |
|--------|----------|
| Cache-Control | max-age, no-cache, no-store |
| ETag | Версия ресурса |
| Last-Modified | Время изменения |
| If-None-Match | Условный запрос по ETag |
| If-Modified-Since | Условный запрос по времени |

## Keep-Alive vs Connection Pooling

**Keep-Alive** — одно TCP соединение для нескольких HTTP запросов последовательно.

**Connection Pooling** — пул соединений, переиспользуемых разными запросами параллельно.

## Head-of-Line Blocking

### HTTP/1.1
Запросы в одном соединении обрабатываются последовательно. Медленный запрос блокирует остальные.

**Решение:** несколько соединений (браузеры открывают 6-8).

### HTTP/2
Мультиплексирование решает проблему на уровне HTTP, но TCP всё ещё имеет HOL blocking — потеря одного пакета блокирует все потоки.

### HTTP/3 (QUIC)
Потоки независимы на уровне транспорта. Потеря пакета одного потока не блокирует другие.

## Типовые вопросы

### Q: Разница между HTTP/1.1 и HTTP/2?
**A:** HTTP/2: бинарный (не текстовый), мультиплексирование (много запросов в одном соединении), сжатие заголовков (HPACK), server push, приоритизация. Решает HOL blocking на уровне HTTP.

### Q: Что такое идемпотентность и какие методы идемпотентны?
**A:** Повторный вызов даёт тот же результат. GET, PUT, DELETE — идемпотентны. POST, PATCH — нет. Важно для retry логики.

### Q: Разница между 401 и 403?
**A:** 401 Unauthorized — не аутентифицирован (кто ты?). 403 Forbidden — аутентифицирован, но нет прав (тебе нельзя).

### Q: Как работает HTTP кэширование?
**A:** Cache-Control определяет политику (max-age, no-cache). ETag/Last-Modified для валидации. Условные запросы (If-None-Match) возвращают 304 если не изменилось.

### Q: Что такое CORS?
**A:** Cross-Origin Resource Sharing. Браузер блокирует запросы к другому origin. Сервер разрешает через заголовки: Access-Control-Allow-Origin, Access-Control-Allow-Methods. Preflight запрос (OPTIONS) для "сложных" запросов.

### Q: Разница между cookie и header для аутентификации?
**A:** Cookie: автоматически отправляется браузером, уязвим к CSRF, httpOnly защищает от XSS. Header (Bearer token): явно добавляется кодом, не уязвим к CSRF, хранится в localStorage (уязвим к XSS).

### Q: Что такое HTTP/3 и зачем он нужен?
**A:** Основан на QUIC (UDP). Решает HOL blocking на уровне транспорта, быстрее установка соединения (0-RTT), connection migration при смене сети.

### Q: Как работает chunked transfer encoding?
**A:** Тело передаётся частями без заранее известного размера. Каждый chunk: размер + данные. Последний chunk размера 0. Используется для streaming.

## Оптимизация HTTP

1. **Keep-Alive** — переиспользование соединений
2. **Compression** — gzip/brotli для тела
3. **Caching** — правильные Cache-Control
4. **HTTP/2** — мультиплексирование
5. **CDN** — географически близкие серверы
6. **Connection pooling** — на клиенте
