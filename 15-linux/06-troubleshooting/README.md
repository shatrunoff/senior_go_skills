# Troubleshooting в Linux

## Общий подход к диагностике

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Troubleshooting Flow                              │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  1. Симптомы → 2. Гипотеза → 3. Проверка → 4. Решение              │
│                      ↑              │                                │
│                      └──────────────┘                                │
│                                                                      │
│  Ключевые области:                                                   │
│  • CPU          • Memory        • Disk I/O                          │
│  • Network      • Processes     • Logs                              │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Быстрая диагностика (первые 60 секунд)

```bash
# 1. Load average
uptime
# load average: 1.50, 2.30, 3.10
# Если > количества CPU - система перегружена

# 2. Kernel messages
dmesg | tail
dmesg -T | tail             # С timestamps

# 3. System-wide stats
vmstat 1 5                  # 5 итераций по 1 сек

# 4. CPU по ядрам
mpstat -P ALL 1 3

# 5. Процессы
top -bn1 | head -20
ps aux --sort=-%cpu | head

# 6. Memory
free -h

# 7. Disk I/O
iostat -xz 1 3

# 8. Network
sar -n DEV 1 3
ss -s

# 9. Filesystem
df -h
df -i

# 10. Логи
tail -100 /var/log/syslog
journalctl -p err --since "1 hour ago"
```

---

## CPU

### Диагностика

```bash
# Load average
uptime
cat /proc/loadavg

# CPU usage
top
htop
mpstat -P ALL 1             # По ядрам

# Процессы по CPU
ps aux --sort=-%cpu | head
pidstat 1                   # CPU по процессам

# Профилирование
perf top                    # Realtime
perf record -g ./app        # Запись
perf report                 # Анализ
```

### Типичные проблемы

| Симптом | Возможная причина | Решение |
|---------|-------------------|---------|
| High load, low CPU | I/O wait | Проверить диски |
| 100% CPU одним процессом | Бесконечный цикл, утечка | Профилирование, strace |
| High system CPU | Много syscalls | strace, perf |
| High iowait | Медленные диски | iostat, iotop |

---

## Memory

### Диагностика

```bash
# Общая информация
free -h
cat /proc/meminfo

# По процессам
ps aux --sort=-%mem | head
top (нажать M)
smem -tk                    # Более точно

# Детали процесса
pmap -x <pid>
cat /proc/<pid>/status | grep -i mem
cat /proc/<pid>/smaps

# OOM killer
dmesg | grep -i "out of memory"
journalctl -k | grep -i oom
```

### Понимание free -h

```
              total        used        free      shared  buff/cache   available
Mem:           15Gi       8.0Gi       1.0Gi       500Mi       6.0Gi       6.5Gi
Swap:          2.0Gi       100Mi       1.9Gi

# available - сколько реально доступно (free + reclaimable cache)
# buff/cache - может быть освобождено при необходимости
```

### Типичные проблемы

| Симптом | Возможная причина | Решение |
|---------|-------------------|---------|
| OOM killer | Утечка памяти | Найти процесс, увеличить память |
| High swap usage | Недостаточно RAM | Добавить RAM, оптимизировать |
| Memory не освобождается | Утечка, cache | Проверить процессы |

---

## Disk I/O

### Диагностика

```bash
# Общая статистика
iostat -xz 1
iotop                       # По процессам

# Детали
cat /proc/diskstats
sar -d 1 5

# Latency
ioping /dev/sda
fio --name=test --rw=randread --bs=4k --runtime=60

# Что читает/пишет процесс
strace -e trace=read,write -p <pid>
lsof -p <pid>
```

### Понимание iostat

```
Device   r/s    w/s   rkB/s   wkB/s  await  %util
sda     50.00  100.00  200.00  400.00  5.00  60.00

# r/s, w/s - операций в секунду
# await - среднее время ожидания (ms)
# %util - процент времени занятости (>80% - проблема)
```

### Типичные проблемы

| Симптом | Возможная причина | Решение |
|---------|-------------------|---------|
| High %util | Диск перегружен | Оптимизация, SSD, RAID |
| High await | Медленный диск | Проверить здоровье диска |
| High iowait в top | I/O bottleneck | iotop, оптимизация |

---

## Network

### Диагностика

```bash
# Интерфейсы
ip addr
ip link
ethtool eth0

# Статистика
netstat -s
ss -s
sar -n DEV 1

# Соединения
ss -tan
netstat -an

# Трафик
iftop
nethogs
tcpdump -i eth0

# DNS
dig example.com
nslookup example.com

# Connectivity
ping host
traceroute host
mtr host
```

### Типичные проблемы

| Симптом | Возможная причина | Решение |
|---------|-------------------|---------|
| Connection refused | Сервис не запущен | Проверить процесс, порт |
| Connection timeout | Firewall, routing | iptables, traceroute |
| Slow network | Congestion, packet loss | mtr, tcpdump |
| Too many TIME_WAIT | Много коротких соединений | Tune kernel params |

---

## Логи

### Основные логи

```bash
# Системные
/var/log/syslog             # Debian/Ubuntu
/var/log/messages           # CentOS/RHEL
/var/log/dmesg              # Kernel ring buffer
/var/log/auth.log           # Аутентификация
/var/log/kern.log           # Kernel

# Приложения
/var/log/nginx/
/var/log/postgresql/
/var/log/mysql/

# journald
journalctl                  # Все логи
journalctl -u nginx         # Конкретный сервис
journalctl -f               # Follow
journalctl -p err           # Только ошибки
journalctl --since "1 hour ago"
journalctl -k               # Kernel messages
```

### Анализ логов

```bash
# Поиск ошибок
grep -i error /var/log/syslog
grep -E "error|fail|warn" /var/log/app.log

# Подсчёт
grep -c "ERROR" app.log
awk '/ERROR/ {count++} END {print count}' app.log

# Топ ошибок
grep "ERROR" app.log | sort | uniq -c | sort -rn | head

# По времени
awk '/2024-01-14 10:/ {print}' app.log

# Realtime
tail -f /var/log/app.log | grep --line-buffered ERROR
```

---

## Strace и отладка

### strace

```bash
# Трассировка syscalls
strace ./app
strace -p <pid>             # Attach к процессу

# Фильтрация
strace -e trace=open,read,write ./app
strace -e trace=network ./app
strace -e trace=file ./app

# С временем
strace -t ./app             # Время
strace -T ./app             # Длительность syscall
strace -c ./app             # Статистика

# В файл
strace -o trace.log ./app
```

### ltrace

```bash
# Трассировка library calls
ltrace ./app
ltrace -p <pid>
```

### gdb

```bash
# Отладка
gdb ./app
gdb -p <pid>                # Attach

# Команды gdb
run                         # Запустить
break main                  # Breakpoint
continue                    # Продолжить
next                        # Следующая строка
step                        # Войти в функцию
print var                   # Значение переменной
backtrace                   # Stack trace
quit                        # Выход
```

---

## Производительность Go приложений

### pprof

```bash
# Включить в приложении
import _ "net/http/pprof"
go func() { http.ListenAndServe(":6060", nil) }()

# CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Memory profile
go tool pprof http://localhost:6060/debug/pprof/heap

# Goroutines
go tool pprof http://localhost:6060/debug/pprof/goroutine

# Команды pprof
top                         # Топ функций
list funcname               # Исходный код
web                         # Граф в браузере
```

### Полезные метрики

```bash
# File descriptors
ls /proc/<pid>/fd | wc -l
cat /proc/<pid>/limits | grep "open files"

# Goroutines
curl http://localhost:6060/debug/pprof/goroutine?debug=1 | head

# Memory
curl http://localhost:6060/debug/pprof/heap?debug=1
```

---

## Чеклист для troubleshooting

### Приложение не запускается

```bash
# 1. Проверить логи
journalctl -u myapp -n 50
tail -50 /var/log/myapp.log

# 2. Проверить права
ls -la /opt/myapp/
ls -la /var/lib/myapp/

# 3. Проверить порт
ss -tlnp | grep :8080
lsof -i :8080

# 4. Проверить зависимости
ldd /opt/myapp/bin/app

# 5. Запустить вручную
/opt/myapp/bin/app
```

### Приложение медленное

```bash
# 1. CPU
top, htop
perf top

# 2. Memory
free -h
pmap -x <pid>

# 3. I/O
iostat -xz 1
iotop

# 4. Network
ss -s
tcpdump

# 5. Профилирование
go tool pprof
```

### Приложение падает

```bash
# 1. Логи
journalctl -u myapp
dmesg | tail

# 2. Core dump
ulimit -c unlimited
# /var/lib/systemd/coredump/

# 3. OOM
dmesg | grep -i oom
journalctl -k | grep -i oom

# 4. Strace
strace -f -p <pid>
```

---

## Вопросы на собеседовании

1. **Как диагностировать высокий load average?**
   - Проверить CPU: `top`, `mpstat`
   - Проверить I/O wait: `iostat`, `iotop`
   - Проверить процессы: `ps aux --sort=-%cpu`

2. **Приложение потребляет много памяти. Как найти причину?**
   - `pmap -x <pid>`
   - `cat /proc/<pid>/smaps`
   - pprof heap profile

3. **Как найти, что занимает диск?**
   ```bash
   du -sh /* | sort -rh | head
   ncdu /
   ```

4. **Как отследить syscalls процесса?**
   ```bash
   strace -p <pid>
   strace -e trace=network -p <pid>
   ```

5. **Как найти причину OOM kill?**
   ```bash
   dmesg | grep -i "out of memory"
   journalctl -k | grep -i oom
   ```

6. **Как проверить, почему сервис не запускается?**
   ```bash
   systemctl status myapp
   journalctl -u myapp -n 50
   ```

7. **Как найти утечку file descriptors?**
   ```bash
   ls /proc/<pid>/fd | wc -l
   lsof -p <pid> | wc -l
   ```

8. **Как профилировать Go приложение в production?**
   - pprof endpoint
   - `go tool pprof http://localhost:6060/debug/pprof/profile`

9. **Как найти причину высокого iowait?**
   ```bash
   iostat -xz 1
   iotop
   ```

10. **Как анализировать core dump?**
    ```bash
    gdb /path/to/binary /path/to/core
    bt                  # backtrace
    ```
