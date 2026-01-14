# Linux Basics

## Навигация и файлы

```bash
# Навигация
pwd                     # Текущая директория
cd /path/to/dir         # Перейти в директорию
cd ~                    # Домашняя директория
cd -                    # Предыдущая директория
cd ..                   # На уровень выше

# Просмотр
ls                      # Список файлов
ls -la                  # Подробно + скрытые
ls -lh                  # Human-readable размеры
ls -lt                  # Сортировка по времени
tree                    # Дерево директорий
tree -L 2               # Глубина 2 уровня

# Создание/удаление
mkdir dir               # Создать директорию
mkdir -p a/b/c          # Создать вложенные
touch file              # Создать файл / обновить время
rm file                 # Удалить файл
rm -r dir               # Удалить директорию рекурсивно
rm -rf dir              # Без подтверждения (ОСТОРОЖНО!)
rmdir dir               # Удалить пустую директорию

# Копирование/перемещение
cp src dst              # Копировать
cp -r src dst           # Рекурсивно
cp -a src dst           # Архивное (сохраняет атрибуты)
mv src dst              # Переместить/переименовать
```

---

## Просмотр файлов

```bash
cat file                # Весь файл
head file               # Первые 10 строк
head -n 20 file         # Первые 20 строк
tail file               # Последние 10 строк
tail -n 20 file         # Последние 20 строк
tail -f file            # Follow (для логов)
tail -F file            # Follow + переоткрытие файла

less file               # Постраничный просмотр
# Навигация в less:
# Space - страница вниз
# b - страница вверх
# / - поиск вперёд
# ? - поиск назад
# n - следующее совпадение
# q - выход

wc file                 # Строки, слова, байты
wc -l file              # Только строки
```

---

## Permissions (права доступа)

```
-rwxr-xr-- 1 user group 4096 Jan 14 10:00 file

│└┬┘└┬┘└┬┘
│ │  │  └── Others (все остальные)
│ │  └───── Group (группа)
│ └──────── User/Owner (владелец)
└────────── Тип (- файл, d директория, l ссылка)

r = read (4)
w = write (2)
x = execute (1)
```

### chmod

```bash
# Символьный формат
chmod u+x file          # Добавить execute владельцу
chmod g-w file          # Убрать write у группы
chmod o=r file          # Установить только read для others
chmod a+x file          # Добавить execute всем (all)
chmod u=rwx,g=rx,o=r file

# Числовой формат
chmod 755 file          # rwxr-xr-x
chmod 644 file          # rw-r--r--
chmod 600 file          # rw------- (приватный файл)
chmod 700 dir           # rwx------ (приватная директория)

# Рекурсивно
chmod -R 755 dir
```

### Типичные права

| Права | Числовой | Использование |
|-------|----------|---------------|
| rwxr-xr-x | 755 | Исполняемые файлы, директории |
| rw-r--r-- | 644 | Обычные файлы |
| rw------- | 600 | Приватные файлы (ключи) |
| rwx------ | 700 | Приватные директории |

### chown

```bash
chown user file              # Сменить владельца
chown user:group file        # Владелец и группа
chown -R user:group dir      # Рекурсивно
chgrp group file             # Только группа
```

### Специальные биты

```bash
# SUID (4) - выполняется с правами владельца
chmod u+s file
chmod 4755 file

# SGID (2) - выполняется с правами группы
chmod g+s file
chmod 2755 dir              # Новые файлы наследуют группу

# Sticky bit (1) - удалять может только владелец
chmod +t dir
chmod 1777 /tmp
```

---

## Пользователи и группы

```bash
# Информация
whoami                  # Текущий пользователь
id                      # UID, GID, группы
id username             # Для конкретного пользователя
groups                  # Группы текущего пользователя
groups username

# Управление пользователями
useradd username        # Создать пользователя
useradd -m -s /bin/bash username  # С домашней директорией и shell
userdel username        # Удалить
userdel -r username     # Удалить с домашней директорией
usermod -aG group user  # Добавить в группу
passwd username         # Сменить пароль

# Группы
groupadd groupname
groupdel groupname
gpasswd -a user group   # Добавить в группу
gpasswd -d user group   # Удалить из группы

# Файлы
/etc/passwd             # Пользователи
/etc/shadow             # Пароли (хеши)
/etc/group              # Группы
```

---

## Поиск

### find

```bash
# По имени
find /path -name "*.go"
find . -name "*.log"
find . -iname "*.GO"    # Case-insensitive

# По типу
find . -type f          # Файлы
find . -type d          # Директории
find . -type l          # Символические ссылки

# По размеру
find . -size +100M      # Больше 100MB
find . -size -1k        # Меньше 1KB

# По времени
find . -mtime -7        # Изменены за последние 7 дней
find . -mmin -60        # Изменены за последние 60 минут
find . -newer file      # Новее чем file

# По правам
find . -perm 644
find . -perm /u+x       # С execute для владельца

# Действия
find . -name "*.tmp" -delete
find . -name "*.go" -exec wc -l {} \;
find . -name "*.go" -exec wc -l {} +   # Эффективнее
find . -type f -exec chmod 644 {} \;

# Комбинации
find . -name "*.log" -size +10M -mtime +30 -delete
find . \( -name "*.go" -o -name "*.mod" \) -type f
```

### grep

```bash
grep "pattern" file
grep -r "pattern" dir           # Рекурсивно
grep -i "pattern" file          # Case-insensitive
grep -n "pattern" file          # С номерами строк
grep -l "pattern" *.go          # Только имена файлов
grep -c "pattern" file          # Количество совпадений
grep -v "pattern" file          # Инвертировать (без pattern)
grep -A 3 "pattern" file        # 3 строки после
grep -B 3 "pattern" file        # 3 строки до
grep -C 3 "pattern" file        # 3 строки до и после
grep -E "regex" file            # Extended regex (egrep)
grep -w "word" file             # Целое слово
grep -o "pattern" file          # Только совпадения

# Примеры
grep -r "func main" --include="*.go" .
grep -rn "TODO" --include="*.go" .
ps aux | grep nginx
cat log.txt | grep -E "ERROR|WARN"
```

### Другие инструменты поиска

```bash
# locate - быстрый поиск по базе
locate filename
updatedb                # Обновить базу

# which/whereis - поиск исполняемых
which go
whereis go

# ag (silver searcher) - быстрый grep
ag "pattern" .
ag -g "\.go$"           # Поиск файлов

# ripgrep (rg) - ещё быстрее
rg "pattern" .
rg -t go "func"
```

---

## Ссылки

```bash
# Hard link - ещё одно имя для того же inode
ln file hardlink
# Ограничения: только файлы, только в пределах FS

# Symbolic link - указатель на путь
ln -s /path/to/file symlink
ln -s /path/to/dir symlink

# Проверка
ls -l symlink           # Показывает -> target
readlink symlink        # Показывает target
readlink -f symlink     # Абсолютный путь
```

### Разница hard vs soft links

| Аспект | Hard Link | Soft Link |
|--------|-----------|-----------|
| Inode | Тот же | Свой |
| Удаление оригинала | Работает | Битая ссылка |
| Директории | Нет | Да |
| Между FS | Нет | Да |
| Размер | 0 (тот же inode) | Длина пути |

---

## Архивы и сжатие

```bash
# tar
tar -cvf archive.tar files/     # Создать
tar -xvf archive.tar            # Распаковать
tar -tvf archive.tar            # Просмотреть содержимое

# tar + gzip
tar -czvf archive.tar.gz files/
tar -xzvf archive.tar.gz

# tar + bzip2
tar -cjvf archive.tar.bz2 files/
tar -xjvf archive.tar.bz2

# tar + xz (лучшее сжатие)
tar -cJvf archive.tar.xz files/
tar -xJvf archive.tar.xz

# Распаковать в директорию
tar -xzvf archive.tar.gz -C /path/to/dir

# gzip/gunzip
gzip file               # file.gz (удаляет оригинал)
gunzip file.gz
gzip -k file            # Сохранить оригинал
zcat file.gz            # Просмотр без распаковки

# zip
zip -r archive.zip dir/
unzip archive.zip
unzip -l archive.zip    # Просмотр содержимого
```

---

## Вопросы на собеседовании

1. **Что означает `chmod 755`?**
   - rwxr-xr-x
   - Владелец: read, write, execute
   - Группа и остальные: read, execute

2. **Разница между hard и soft link?**
   - Hard: тот же inode, не работает для директорий
   - Soft: указатель на путь, может быть битым

3. **Как найти все .go файлы больше 1MB?**
   ```bash
   find . -name "*.go" -size +1M
   ```

4. **Как рекурсивно изменить права?**
   ```bash
   chmod -R 755 dir/
   find dir -type f -exec chmod 644 {} \;
   find dir -type d -exec chmod 755 {} \;
   ```

5. **Что такое sticky bit?**
   - Только владелец может удалять файлы
   - Используется в /tmp
   - chmod +t или 1777

6. **Как добавить пользователя в группу?**
   ```bash
   usermod -aG groupname username
   ```

7. **Как посмотреть последние 100 строк лога в реальном времени?**
   ```bash
   tail -n 100 -f /var/log/app.log
   ```
