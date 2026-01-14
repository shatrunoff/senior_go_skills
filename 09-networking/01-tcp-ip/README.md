# TCP/IP

## TCP vs UDP

| Характеристика | TCP | UDP |
|----------------|-----|-----|
| Соединение | Connection-oriented | Connectionless |
| Надёжность | Гарантированная доставка | Best effort |
| Порядок | Сохраняется | Не гарантируется |
| Flow control | Есть | Нет |
| Congestion control | Есть | Нет |
| Overhead | Высокий (20+ байт заголовок) | Низкий (8 байт) |
| Скорость | Медленнее | Быстрее |

### Когда TCP
- HTTP/HTTPS
- Email (SMTP, IMAP)
- Базы данных
- Файловые передачи
- Всё где важна целостность

### Когда UDP
- DNS запросы
- Видео/аудио стриминг
- Онлайн игры
- VoIP
- Всё где важна скорость и допустима потеря

## TCP Three-Way Handshake

```
Client                    Server
   │                         │
   │──── SYN (seq=x) ───────►│
   │                         │
   │◄─── SYN-ACK ────────────│
   │     (seq=y, ack=x+1)    │
   │                         │
   │──── ACK (ack=y+1) ─────►│
   │                         │
   │     Connection          │
   │     Established         │
```

**Зачем три шага?**
- Синхронизация sequence numbers
- Подтверждение что обе стороны готовы
- Защита от старых дубликатов

## TCP Connection Termination

```
Client                    Server
   │                         │
   │──── FIN ───────────────►│
   │                         │
   │◄─── ACK ────────────────│
   │                         │
   │◄─── FIN ────────────────│
   │                         │
   │──── ACK ───────────────►│
   │                         │
   │     Connection          │
   │     Closed              │
```

**TIME_WAIT** — клиент ждёт 2*MSL (Maximum Segment Lifetime) после последнего ACK. Защита от потерянных пакетов.

## TCP Flow Control

**Sliding Window** — получатель сообщает сколько данных может принять (window size). Отправитель не превышает это значение.

**Проблема:** если window = 0, отправитель останавливается и периодически проверяет (Zero Window Probe).

## TCP Congestion Control

Алгоритмы предотвращения перегрузки сети:

### Slow Start
Начинаем с маленького congestion window, удваиваем каждый RTT до порога.

### Congestion Avoidance
После порога растём линейно.

### Fast Retransmit
3 duplicate ACK → немедленная ретрансмиссия без ожидания таймаута.

### Fast Recovery
После fast retransmit не сбрасываем window до 1, а уменьшаем вдвое.

## Сокеты

**Socket** — endpoint для коммуникации. Идентифицируется: IP + Port + Protocol.

**Типы:**
- Stream socket (SOCK_STREAM) — TCP
- Datagram socket (SOCK_DGRAM) — UDP
- Raw socket — прямой доступ к IP

## Типовые вопросы

### Q: Объясните TCP three-way handshake
**A:** Клиент отправляет SYN с начальным sequence number. Сервер отвечает SYN-ACK со своим sequence и подтверждением. Клиент отправляет ACK. Нужно для синхронизации sequence numbers и подтверждения готовности обеих сторон.

### Q: Почему TCP надёжный, а UDP нет?
**A:** TCP: подтверждения (ACK), ретрансмиссия потерянных пакетов, sequence numbers для порядка, checksums. UDP: только checksum, нет подтверждений и ретрансмиссии.

### Q: Что такое TIME_WAIT и зачем он нужен?
**A:** Состояние после закрытия соединения (2*MSL, обычно 60 сек). Нужен чтобы: 1) последний ACK дошёл до сервера, 2) старые пакеты этого соединения не попали в новое соединение с теми же портами.

### Q: Как TCP обеспечивает порядок пакетов?
**A:** Sequence numbers. Каждый байт нумеруется. Получатель собирает пакеты в правильном порядке, запрашивает пропущенные.

### Q: Что такое TCP backlog?
**A:** Очередь соединений в состоянии SYN_RECEIVED (incomplete) и ESTABLISHED (complete), ожидающих accept(). При переполнении новые SYN отбрасываются.

### Q: Как работает Nagle's algorithm?
**A:** Буферизует маленькие пакеты, отправляет когда: 1) накопилось MSS данных, или 2) получен ACK предыдущего. Уменьшает overhead, но добавляет latency. Отключается TCP_NODELAY.

### Q: Что такое TCP keepalive?
**A:** Периодические probe пакеты для проверки что соединение живо. Обнаруживает "мёртвые" соединения когда нет активности.

### Q: Разница между close() и shutdown()?
**A:** close() — закрывает сокет полностью. shutdown() — можно закрыть только чтение или только запись (half-close). Полезно для graceful shutdown.

## Проблемы и решения

### Too many TIME_WAIT
**Причина:** много короткоживущих соединений.
**Решения:** 
- SO_REUSEADDR
- Connection pooling
- Keep-alive соединения

### Connection refused
**Причина:** никто не слушает на порту, или backlog переполнен.

### Connection timeout
**Причина:** сервер недоступен, firewall блокирует, сеть перегружена.

### Slow connection
**Причина:** высокий RTT, packet loss, congestion.

## Важные параметры сокетов

| Параметр | Описание |
|----------|----------|
| SO_REUSEADDR | Переиспользовать адрес в TIME_WAIT |
| SO_KEEPALIVE | Включить TCP keepalive |
| TCP_NODELAY | Отключить Nagle's algorithm |
| SO_RCVBUF | Размер receive buffer |
| SO_SNDBUF | Размер send buffer |
| SO_TIMEOUT | Таймаут операций |
