# Filesystem в Linux

## Структура файловой системы

```
/
├── bin/        # Основные команды (ls, cp, mv)
├── boot/       # Загрузчик, ядро
├── dev/        # Устройства
├── etc/        # Конфигурация системы
├── home/       # Домашние директории пользователей
├── lib/        # Библиотеки
├── media/      # Съёмные носители
├── mnt/        # Временные монтирования
├── opt/        # Дополнительное ПО
├── proc/       # Виртуальная FS (информация о процессах)
├── root/       # Домашняя директория root
├── run/        # Runtime данные
├── sbin/       # Системные команды
├── srv/        # Данные сервисов
├── sys/        # Виртуальная FS (информация о системе)
├── tmp/        # Временные файлы
├── usr/        # Пользовательские программы
│   ├── bin/
│   ├── lib/
│   ├── local/
│   └── share/
└── var/        # Изменяемые данные
    ├── log/    # Логи
    ├── lib/    # Данные приложений
    └── tmp/
```

---

## Информация о дисках

### df (disk free)

```bash
df                          # Все файловые системы
df -h                       # Human-readable
df -hT                      # С типом FS
df -i                       # Inodes
df /path                    # Конкретный путь
```

### du (disk usage)

```bash
du -sh /path                # Размер директории
du -sh *                    # Размер каждого элемента
du -h --max-depth=1         # Только первый уровень
du -ah | sort -rh | head    # Топ по размеру

# ncdu - интерактивный du
ncdu /path
```

### lsblk

```bash
lsblk                       # Блочные устройства
lsblk -f                    # С файловыми системами
lsblk -o NAME,SIZE,TYPE,MOUNTPOINT
```

### fdisk/parted

```bash
fdisk -l                    # Список дисков и разделов
parted -l                   # То же, но лучше для GPT

# Информация о разделе
blkid                       # UUID и типы FS
lsblk -f
```

---

## Монтирование

```bash
# Монтирование
mount /dev/sdb1 /mnt/data
mount -t ext4 /dev/sdb1 /mnt/data
mount -o ro /dev/sdb1 /mnt/data     # Read-only

# Размонтирование
umount /mnt/data
umount -l /mnt/data         # Lazy (когда занято)
umount -f /mnt/data         # Force

# Просмотр
mount                       # Все монтирования
cat /etc/mtab
cat /proc/mounts

# Кто использует
fuser -m /mnt/data
lsof +D /mnt/data
```

### /etc/fstab

```bash
# Формат: device  mountpoint  fstype  options  dump  pass
/dev/sda1       /           ext4    defaults        0 1
/dev/sdb1       /data       ext4    defaults        0 2
UUID=xxx        /backup     ext4    defaults,noatime 0 2
//server/share  /mnt/share  cifs    credentials=/etc/creds 0 0

# Применить fstab
mount -a
```

---

## Inodes

```bash
# Inode содержит метаданные файла:
# - Тип файла
# - Права доступа
# - Владелец/группа
# - Размер
# - Timestamps
# - Указатели на блоки данных
# НЕ содержит: имя файла (хранится в директории)

# Просмотр inodes
ls -i                       # Номер inode
df -i                       # Использование inodes
stat file                   # Подробная информация

# Проблема: закончились inodes
# Много мелких файлов могут исчерпать inodes раньше места
```

---

## Типы файлов

```bash
# В выводе ls -l первый символ:
# -  обычный файл
# d  директория
# l  символическая ссылка
# c  character device
# b  block device
# p  named pipe (FIFO)
# s  socket

# Определить тип
file filename
stat filename
```

---

## Специальные файловые системы

### /proc

```bash
# Виртуальная FS с информацией о системе и процессах
cat /proc/cpuinfo
cat /proc/meminfo
cat /proc/loadavg
cat /proc/uptime
cat /proc/version
cat /proc/cmdline           # Параметры ядра

# Информация о процессе
cat /proc/<pid>/status
cat /proc/<pid>/cmdline
cat /proc/<pid>/environ
ls /proc/<pid>/fd
```

### /sys

```bash
# Информация о устройствах и драйверах
ls /sys/class/net/          # Сетевые интерфейсы
cat /sys/class/net/eth0/address
ls /sys/block/              # Блочные устройства
```

### /dev

```bash
# Файлы устройств
/dev/null                   # Чёрная дыра
/dev/zero                   # Источник нулей
/dev/random                 # Случайные данные (блокирующий)
/dev/urandom                # Случайные данные (неблокирующий)
/dev/sda                    # Первый диск
/dev/sda1                   # Первый раздел
/dev/tty                    # Текущий терминал
```

---

## Работа с файлами

### Создание файлов определённого размера

```bash
# Пустой файл
truncate -s 1G file

# Заполненный нулями
dd if=/dev/zero of=file bs=1M count=1024

# Случайные данные
dd if=/dev/urandom of=file bs=1M count=100
```

### Проверка целостности

```bash
# Контрольные суммы
md5sum file
sha256sum file
sha256sum -c checksums.txt  # Проверить

# Сравнение файлов
diff file1 file2
diff -u file1 file2         # Unified format
cmp file1 file2             # Бинарное сравнение
```

### Синхронизация

```bash
# rsync
rsync -av src/ dst/
rsync -avz src/ user@host:dst/
rsync -av --delete src/ dst/    # Удалять лишнее
rsync -av --exclude='*.log' src/ dst/
rsync -avP src/ dst/            # Progress

# sync - сброс буферов на диск
sync
```

---

## LVM (Logical Volume Manager)

```bash
# Структура: Physical Volume → Volume Group → Logical Volume

# Просмотр
pvs                         # Physical volumes
vgs                         # Volume groups
lvs                         # Logical volumes
pvdisplay
vgdisplay
lvdisplay

# Создание
pvcreate /dev/sdb
vgcreate myvg /dev/sdb
lvcreate -L 10G -n mylv myvg
mkfs.ext4 /dev/myvg/mylv
mount /dev/myvg/mylv /mnt

# Расширение
lvextend -L +5G /dev/myvg/mylv
resize2fs /dev/myvg/mylv    # Для ext4
```

---

## Квоты

```bash
# Включение квот в /etc/fstab
# /dev/sda1 /home ext4 defaults,usrquota,grpquota 0 2

# Инициализация
quotacheck -cug /home
quotaon /home

# Установка квоты
edquota -u username
edquota -g groupname

# Просмотр
quota -u username
repquota /home
```

---

## Вопросы на собеседовании

1. **Что такое inode?**
   - Структура данных с метаданными файла
   - Содержит: права, владелец, размер, timestamps, указатели на блоки
   - Не содержит имя файла

2. **Разница между hard и soft link?**
   - Hard: тот же inode, работает после удаления оригинала
   - Soft: указатель на путь, может быть битым

3. **Как найти большие файлы?**
   ```bash
   find / -type f -size +100M
   du -ah / | sort -rh | head -20
   ```

4. **Что делать если "No space left on device" но df показывает место?**
   - Проверить inodes: `df -i`
   - Проверить deleted files: `lsof | grep deleted`
   - Проверить reserved space

5. **Как узнать, что занимает директорию?**
   ```bash
   fuser -m /mnt/data
   lsof +D /mnt/data
   ```

6. **Что такое /proc и /sys?**
   - /proc: виртуальная FS с информацией о процессах и системе
   - /sys: виртуальная FS с информацией о устройствах

7. **Как расширить файловую систему?**
   ```bash
   # LVM
   lvextend -L +10G /dev/vg/lv
   resize2fs /dev/vg/lv
   ```

8. **Что такое mount namespace?**
   - Изоляция точек монтирования
   - Используется в контейнерах
   - Каждый namespace видит свои монтирования

9. **Как проверить файловую систему?**
   ```bash
   fsck /dev/sda1              # Нужно размонтировать
   fsck -n /dev/sda1           # Только проверка
   ```

10. **Что такое journaling в файловых системах?**
    - Журналирование операций перед выполнением
    - Защита от повреждений при сбое
    - ext4, XFS, Btrfs поддерживают
