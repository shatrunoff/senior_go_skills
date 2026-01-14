# Linux Networking

## Сетевые интерфейсы

```bash
# Просмотр интерфейсов
ip addr                     # Современный способ
ip a                        # Сокращённо
ifconfig                    # Устаревший

# Конкретный интерфейс
ip addr show eth0

# Включить/выключить
ip link set eth0 up
ip link set eth0 down

# Добавить IP
ip addr add 192.168.1.100/24 dev eth0
ip addr del 192.168.1.100/24 dev eth0
```

---

## Порты и соединения

### ss (современная замена netstat)

```bash
# Все соединения
ss -a

# TCP соединения
ss -t                       # Established
ss -ta                      # Все (включая LISTEN)
ss -tl                      # Только LISTEN

# UDP
ss -u
ss -ul

# С номерами портов (не резолвить имена)
ss -n
ss -tln                     # TCP LISTEN с номерами

# С процессами
ss -tlnp                    # Какой процесс слушает

# Фильтрация
ss -tln sport = :8080       # Порт 8080
ss -tln 'sport = :80 or sport = :443'
ss state established
ss state time-wait

# Статистика
ss -s
```

### netstat (устаревший, но часто спрашивают)

```bash
netstat -tlnp               # TCP LISTEN с процессами
netstat -ulnp               # UDP
netstat -an                 # Все соединения
netstat -rn                 # Таблица маршрутизации
```

### lsof

```bash
# Кто использует порт
lsof -i :8080
lsof -i TCP:8080

# Все сетевые соединения процесса
lsof -i -a -p <pid>

# Файлы, открытые процессом
lsof -p <pid>

# Кто открыл файл
lsof /var/log/syslog
```

### Что занимает порт?

```bash
# Способ 1: ss
ss -tlnp | grep :8080

# Способ 2: lsof
lsof -i :8080

# Способ 3: fuser
fuser 8080/tcp
fuser -k 8080/tcp           # Убить процесс
```

---

## DNS

```bash
# Резолвинг
nslookup example.com
dig example.com
dig +short example.com
dig example.com MX          # MX записи
dig example.com ANY         # Все записи
dig @8.8.8.8 example.com    # Конкретный DNS сервер

host example.com

# Обратный DNS
dig -x 8.8.8.8
nslookup 8.8.8.8

# Локальный резолвинг
getent hosts example.com
cat /etc/hosts
cat /etc/resolv.conf        # DNS серверы

# Очистка DNS кэша
systemd-resolve --flush-caches
```

---

## Диагностика сети

### ping

```bash
ping example.com
ping -c 5 example.com       # 5 пакетов
ping -i 0.2 example.com     # Интервал 0.2 сек
ping -s 1000 example.com    # Размер пакета
```

### traceroute

```bash
traceroute example.com
traceroute -n example.com   # Без DNS
traceroute -T example.com   # TCP вместо UDP

# mtr - комбинация ping и traceroute
mtr example.com
mtr -n example.com
```

### curl

```bash
# Базовые запросы
curl http://example.com
curl -I http://example.com          # Только headers
curl -v http://example.com          # Verbose
curl -s http://example.com          # Silent

# POST
curl -X POST -d "data" http://example.com
curl -X POST -H "Content-Type: application/json" \
     -d '{"key":"value"}' http://example.com

# С аутентификацией
curl -u user:pass http://example.com
curl -H "Authorization: Bearer token" http://example.com

# Сохранение
curl -o file.html http://example.com
curl -O http://example.com/file.zip

# Следовать редиректам
curl -L http://example.com

# Таймауты
curl --connect-timeout 5 --max-time 10 http://example.com

# Проверка SSL
curl -k https://example.com         # Игнорировать SSL ошибки
curl --cacert ca.crt https://example.com

# Timing
curl -w "@curl-format.txt" -o /dev/null -s http://example.com
# curl-format.txt:
# time_namelookup: %{time_namelookup}\n
# time_connect: %{time_connect}\n
# time_total: %{time_total}\n
```

### wget

```bash
wget http://example.com/file.zip
wget -O output.zip http://example.com/file.zip
wget -c http://example.com/file.zip     # Продолжить загрузку
wget -r http://example.com              # Рекурсивно
wget --spider http://example.com        # Проверить доступность
```

### nc (netcat)

```bash
# Проверка порта
nc -zv example.com 80
nc -zv example.com 80-100   # Диапазон

# Простой сервер
nc -l 8080

# Отправка данных
echo "GET / HTTP/1.0\r\n\r\n" | nc example.com 80

# Передача файла
# Сервер: nc -l 8080 > file
# Клиент: nc server 8080 < file
```

### tcpdump

```bash
# Весь трафик на интерфейсе
tcpdump -i eth0

# Конкретный порт
tcpdump -i eth0 port 80
tcpdump -i eth0 port 80 or port 443

# Конкретный хост
tcpdump -i eth0 host 192.168.1.1

# HTTP трафик
tcpdump -i eth0 -A port 80

# Сохранить в файл
tcpdump -i eth0 -w capture.pcap
tcpdump -r capture.pcap     # Прочитать

# Фильтры
tcpdump -i eth0 'tcp[tcpflags] & tcp-syn != 0'  # SYN пакеты
tcpdump -i eth0 'tcp port 80 and host 10.0.0.1'
```

---

## Firewall (iptables/nftables)

### iptables

```bash
# Просмотр правил
iptables -L                 # Все цепочки
iptables -L -n -v           # С номерами и счётчиками
iptables -L INPUT -n --line-numbers

# Разрешить порт
iptables -A INPUT -p tcp --dport 80 -j ACCEPT
iptables -A INPUT -p tcp --dport 443 -j ACCEPT

# Разрешить с конкретного IP
iptables -A INPUT -s 192.168.1.0/24 -p tcp --dport 22 -j ACCEPT

# Заблокировать
iptables -A INPUT -s 10.0.0.1 -j DROP

# Удалить правило
iptables -D INPUT 3         # По номеру
iptables -D INPUT -s 10.0.0.1 -j DROP

# Сохранить/восстановить
iptables-save > /etc/iptables.rules
iptables-restore < /etc/iptables.rules
```

### ufw (Ubuntu)

```bash
ufw status
ufw enable
ufw disable

ufw allow 80/tcp
ufw allow 443/tcp
ufw allow from 192.168.1.0/24 to any port 22

ufw deny 23/tcp
ufw delete allow 80/tcp
```

### firewalld (CentOS/RHEL)

```bash
firewall-cmd --state
firewall-cmd --list-all

firewall-cmd --add-port=80/tcp --permanent
firewall-cmd --add-service=http --permanent
firewall-cmd --reload
```

---

## Маршрутизация

```bash
# Таблица маршрутизации
ip route
ip route show
route -n                    # Устаревший

# Default gateway
ip route | grep default

# Добавить маршрут
ip route add 10.0.0.0/8 via 192.168.1.1
ip route add 10.0.0.0/8 via 192.168.1.1 dev eth0

# Удалить
ip route del 10.0.0.0/8

# Добавить default gateway
ip route add default via 192.168.1.1
```

---

## Сетевые файлы конфигурации

```bash
/etc/hosts                  # Локальный DNS
/etc/resolv.conf            # DNS серверы
/etc/hostname               # Имя хоста
/etc/network/interfaces     # Debian/Ubuntu
/etc/sysconfig/network-scripts/  # CentOS/RHEL
/etc/netplan/               # Ubuntu 18.04+
```

### /etc/hosts

```
127.0.0.1       localhost
192.168.1.10    myserver.local myserver
10.0.0.5        database.local
```

### /etc/resolv.conf

```
nameserver 8.8.8.8
nameserver 8.8.4.4
search example.com
```

---

## Вопросы на собеседовании

1. **Как узнать, что занимает порт 8080?**
   ```bash
   ss -tlnp | grep :8080
   lsof -i :8080
   ```

2. **Как проверить, открыт ли порт на удалённом сервере?**
   ```bash
   nc -zv server.com 80
   telnet server.com 80
   curl -v telnet://server.com:80
   ```

3. **Разница между TCP и UDP?**
   - TCP: надёжный, с установлением соединения, гарантия доставки
   - UDP: ненадёжный, без соединения, быстрее

4. **Что такое NAT?**
   - Network Address Translation
   - Преобразование IP адресов
   - Позволяет нескольким устройствам использовать один внешний IP

5. **Как посмотреть все установленные TCP соединения?**
   ```bash
   ss -tn state established
   netstat -tn | grep ESTABLISHED
   ```

6. **Что такое CIDR нотация?**
   - Classless Inter-Domain Routing
   - 192.168.1.0/24 = 256 адресов (маска 255.255.255.0)
   - /24 = 24 бита для сети, 8 для хостов

7. **Как добавить статический маршрут?**
   ```bash
   ip route add 10.0.0.0/8 via 192.168.1.1
   ```

8. **Как посмотреть DNS записи домена?**
   ```bash
   dig example.com
   dig example.com MX
   dig example.com NS
   ```

9. **Что такое loopback интерфейс?**
   - Виртуальный интерфейс (lo)
   - IP: 127.0.0.1
   - Для локальной коммуникации

10. **Как отследить путь пакета до сервера?**
    ```bash
    traceroute example.com
    mtr example.com
    ```
