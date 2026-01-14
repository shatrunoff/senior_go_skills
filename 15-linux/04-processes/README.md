# Processes в Linux

## Просмотр процессов

### ps

```bash
ps                          # Процессы текущего терминала
ps aux                      # Все процессы (BSD стиль)
ps -ef                      # Все процессы (POSIX стиль)

# Фильтрация
ps aux | grep nginx
ps -ef | grep -v grep | grep nginx

# По пользователю
ps -u username

# Дерево процессов
ps auxf
ps -ejH
pstree
pstree -p                   # С PID

# Конкретный процесс
ps -p 1234
ps -p 1234 -o pid,ppid,cmd,%cpu,%mem

# Форматирование
ps -eo pid,ppid,user,%cpu,%mem,stat,cmd --sort=-%cpu | head
ps -eo pid,ppid,user,%cpu,%mem,stat,cmd --sort=-%mem | head
```

### top/htop

```bash
top
# Горячие клавиши:
# P - сортировка по CPU
# M - сортировка по памяти
# k - kill процесс
# r - renice
# 1 - показать все CPU
# q - выход

htop                        # Более удобный интерфейс
```

### Другие инструменты

```bash
# Мониторинг в реальном времени
watch -n 1 'ps aux --sort=-%cpu | head'

# Информация о процессе
cat /proc/<pid>/status
cat /proc/<pid>/cmdline
ls -la /proc/<pid>/fd       # Открытые файлы
cat /proc/<pid>/limits      # Лимиты

# pgrep/pkill
pgrep nginx                 # Найти PID по имени
pgrep -a nginx              # С командной строкой
pkill nginx                 # Убить по имени
pkill -9 nginx              # SIGKILL
```

---

## Управление процессами

### Запуск

```bash
# Foreground
./app

# Background
./app &

# Продолжить после выхода из терминала
nohup ./app &
nohup ./app > output.log 2>&1 &

# disown - отвязать от терминала
./app &
disown

# screen/tmux
screen -S myapp
./app
# Ctrl+A, D - отключиться
screen -r myapp             # Подключиться обратно

tmux new -s myapp
./app
# Ctrl+B, D - отключиться
tmux attach -t myapp
```

### Остановка

```bash
kill <pid>                  # SIGTERM (15) - мягкое завершение
kill -9 <pid>               # SIGKILL (9) - принудительное
kill -HUP <pid>             # SIGHUP (1) - перечитать конфиг

killall nginx               # По имени
pkill -f "pattern"          # По паттерну в cmdline

# Все процессы пользователя
pkill -u username
```

### Job control

```bash
./app                       # Запустить
Ctrl+Z                      # Приостановить (SIGTSTP)
bg                          # Продолжить в фоне
fg                          # Вернуть на передний план
jobs                        # Список jobs
fg %1                       # Конкретный job
kill %1                     # Убить job
```

---

## Сигналы

| Сигнал | Номер | Описание | Действие по умолчанию |
|--------|-------|----------|----------------------|
| SIGHUP | 1 | Hangup | Завершение |
| SIGINT | 2 | Interrupt (Ctrl+C) | Завершение |
| SIGQUIT | 3 | Quit (Ctrl+\) | Core dump |
| SIGKILL | 9 | Kill | Завершение (нельзя перехватить) |
| SIGTERM | 15 | Terminate | Завершение |
| SIGSTOP | 19 | Stop | Приостановка (нельзя перехватить) |
| SIGTSTP | 20 | Terminal stop (Ctrl+Z) | Приостановка |
| SIGCONT | 18 | Continue | Продолжение |
| SIGUSR1 | 10 | User defined | - |
| SIGUSR2 | 12 | User defined | - |

### Обработка сигналов в Go

```go
package main

import (
    "fmt"
    "os"
    "os/signal"
    "syscall"
)

func main() {
    sigs := make(chan os.Signal, 1)
    signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

    go func() {
        sig := <-sigs
        fmt.Printf("Received signal: %v\n", sig)
        // Graceful shutdown
        os.Exit(0)
    }()

    // Main work
    select {}
}
```

---

## Systemd

### Unit файл для Go приложения

```ini
# /etc/systemd/system/myapp.service
[Unit]
Description=My Go Application
After=network.target
Wants=network-online.target

[Service]
Type=simple
User=myapp
Group=myapp
WorkingDirectory=/opt/myapp
ExecStart=/opt/myapp/bin/myapp
ExecReload=/bin/kill -HUP $MAINPID
Restart=on-failure
RestartSec=5
StandardOutput=journal
StandardError=journal
SyslogIdentifier=myapp

# Безопасность
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
ReadWritePaths=/var/lib/myapp

# Лимиты
LimitNOFILE=65535
LimitNPROC=4096

# Environment
Environment=ENV=production
EnvironmentFile=-/etc/myapp/env

[Install]
WantedBy=multi-user.target
```

### Команды systemctl

```bash
# Управление сервисом
systemctl start myapp
systemctl stop myapp
systemctl restart myapp
systemctl reload myapp      # Если поддерживает
systemctl status myapp

# Автозапуск
systemctl enable myapp
systemctl disable myapp
systemctl is-enabled myapp

# Перезагрузка конфигурации
systemctl daemon-reload

# Просмотр
systemctl list-units --type=service
systemctl list-units --state=failed
systemctl show myapp        # Все параметры

# Логи
journalctl -u myapp
journalctl -u myapp -f      # Follow
journalctl -u myapp --since "1 hour ago"
journalctl -u myapp --since today
journalctl -u myapp -n 100  # Последние 100 строк
```

### Типы сервисов

```ini
# simple - процесс запущен сразу (по умолчанию)
Type=simple

# forking - демон форкается
Type=forking
PIDFile=/var/run/myapp.pid

# oneshot - для скриптов
Type=oneshot
RemainAfterExit=yes

# notify - сервис сообщает о готовности
Type=notify
```

---

## Приоритеты и ресурсы

### nice/renice

```bash
# nice value: -20 (высший приоритет) до 19 (низший)
nice -n 10 ./app            # Запустить с низким приоритетом
renice -n 5 -p <pid>        # Изменить приоритет
renice -n -5 -p <pid>       # Повысить (нужен root)
```

### Лимиты (ulimit)

```bash
ulimit -a                   # Все лимиты
ulimit -n                   # Max open files
ulimit -u                   # Max processes
ulimit -v                   # Max virtual memory

# Установить
ulimit -n 65535             # Для текущей сессии

# Постоянно: /etc/security/limits.conf
# myapp soft nofile 65535
# myapp hard nofile 65535
```

### cgroups

```bash
# Просмотр
cat /proc/<pid>/cgroup
systemctl show myapp | grep -i memory
systemctl show myapp | grep -i cpu

# Ограничение в systemd
[Service]
MemoryLimit=512M
CPUQuota=50%
```

---

## /proc filesystem

```bash
# Информация о системе
cat /proc/cpuinfo           # CPU
cat /proc/meminfo           # Память
cat /proc/loadavg           # Load average
cat /proc/uptime            # Uptime
cat /proc/version           # Версия ядра

# Информация о процессе
ls /proc/<pid>/
cat /proc/<pid>/status      # Статус
cat /proc/<pid>/cmdline     # Командная строка
cat /proc/<pid>/environ     # Переменные окружения
cat /proc/<pid>/limits      # Лимиты
cat /proc/<pid>/fd/         # Открытые файлы
cat /proc/<pid>/maps        # Memory maps
cat /proc/<pid>/stat        # Статистика

# Сетевая информация
cat /proc/net/tcp           # TCP соединения
cat /proc/net/udp           # UDP
cat /proc/net/dev           # Сетевые интерфейсы
```

---

## Состояния процессов

```
STAT  Описание
────────────────────────────────
R     Running (выполняется)
S     Sleeping (ожидает события)
D     Uninterruptible sleep (I/O)
Z     Zombie (завершён, ждёт родителя)
T     Stopped (приостановлен)
t     Tracing stop (отладка)

Дополнительные флаги:
<     High priority
N     Low priority
L     Has pages locked in memory
s     Session leader
l     Multi-threaded
+     Foreground process group
```

### Zombie процессы

```bash
# Найти zombie
ps aux | grep Z
ps -eo pid,ppid,stat,cmd | grep Z

# Zombie нельзя убить напрямую
# Нужно убить родительский процесс или он должен вызвать wait()
kill -9 <parent_pid>
```

---

## Вопросы на собеседовании

1. **Как найти процесс, потребляющий больше всего CPU?**
   ```bash
   ps aux --sort=-%cpu | head
   top (нажать P)
   ```

2. **Как найти процесс по порту?**
   ```bash
   lsof -i :8080
   ss -tlnp | grep :8080
   ```

3. **Разница между SIGTERM и SIGKILL?**
   - SIGTERM (15): можно перехватить, graceful shutdown
   - SIGKILL (9): нельзя перехватить, немедленное завершение

4. **Что такое zombie процесс?**
   - Процесс завершился, но родитель не вызвал wait()
   - Занимает запись в таблице процессов
   - Нельзя убить, нужно убить родителя

5. **Как сделать процесс демоном?**
   - nohup + &
   - systemd service
   - screen/tmux
   - Программно: fork, setsid, close fds

6. **Что такое load average?**
   - Среднее количество процессов в очереди
   - Три числа: 1, 5, 15 минут
   - Нормально если < количества CPU

7. **Как увеличить лимит открытых файлов?**
   ```bash
   ulimit -n 65535           # Временно
   # /etc/security/limits.conf  # Постоянно
   ```

8. **Как перезапустить сервис при падении?**
   ```ini
   # systemd
   Restart=on-failure
   RestartSec=5
   ```

9. **Что такое nice value?**
   - Приоритет процесса
   - -20 (высший) до 19 (низший)
   - По умолчанию 0

10. **Как посмотреть открытые файлы процесса?**
    ```bash
    lsof -p <pid>
    ls -la /proc/<pid>/fd
    ```

11. **Как отправить сигнал всем процессам по имени?**
    ```bash
    killall nginx
    pkill nginx
    pkill -f "pattern"
    ```

12. **Что происходит при Ctrl+C?**
    - Отправляется SIGINT (2)
    - Процесс может перехватить и обработать
    - По умолчанию - завершение
