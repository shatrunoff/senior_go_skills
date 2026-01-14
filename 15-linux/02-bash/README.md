# Bash Scripting

## Основы

### Shebang и запуск

```bash
#!/bin/bash
# или
#!/usr/bin/env bash

# Сделать исполняемым
chmod +x script.sh

# Запуск
./script.sh
bash script.sh
source script.sh    # В текущем shell (для переменных)
. script.sh         # То же самое
```

### Режимы отладки

```bash
#!/bin/bash
set -e          # Выход при ошибке
set -u          # Ошибка при использовании неопределённой переменной
set -o pipefail # Ошибка в pipe не игнорируется
set -x          # Печатать команды (debug)

# Комбинация для production скриптов
set -euo pipefail
```

---

## Переменные

```bash
# Присваивание (без пробелов!)
name="John"
count=42
readonly CONST="immutable"

# Использование
echo $name
echo ${name}
echo "Hello, ${name}!"

# Значение по умолчанию
echo ${var:-default}      # Если var не установлена
echo ${var:=default}      # Установить default если не установлена
echo ${var:+alternate}    # alternate если var установлена
echo ${var:?error msg}    # Ошибка если не установлена

# Длина строки
echo ${#name}             # 4

# Подстрока
str="Hello World"
echo ${str:0:5}           # Hello
echo ${str:6}             # World
echo ${str: -5}           # World (пробел важен!)

# Замена
echo ${str/World/Bash}    # Hello Bash (первое)
echo ${str//o/0}          # Hell0 W0rld (все)

# Удаление паттерна
file="/path/to/file.txt"
echo ${file##*/}          # file.txt (удалить до последнего /)
echo ${file%.*}           # /path/to/file (удалить после последней .)
echo ${file%%/*}          # (пусто - удалить всё после первого /)
echo ${file#*/}           # path/to/file.txt (удалить до первого /)
```

### Специальные переменные

```bash
$0          # Имя скрипта
$1, $2...   # Позиционные аргументы
$#          # Количество аргументов
$@          # Все аргументы (как отдельные слова)
$*          # Все аргументы (как одна строка)
$$          # PID текущего процесса
$!          # PID последнего фонового процесса
$?          # Exit code последней команды
$_          # Последний аргумент предыдущей команды
```

### Массивы

```bash
# Создание
arr=(one two three)
arr[0]="first"

# Доступ
echo ${arr[0]}            # first
echo ${arr[@]}            # Все элементы
echo ${#arr[@]}           # Количество элементов
echo ${!arr[@]}           # Индексы

# Добавление
arr+=(four)

# Срез
echo ${arr[@]:1:2}        # two three

# Итерация
for item in "${arr[@]}"; do
    echo "$item"
done

# Ассоциативные массивы (bash 4+)
declare -A map
map[key1]="value1"
map[key2]="value2"
echo ${map[key1]}
echo ${!map[@]}           # Ключи
```

---

## Условия

### if/else

```bash
if [ condition ]; then
    echo "true"
elif [ other_condition ]; then
    echo "other"
else
    echo "false"
fi

# Однострочник
[ condition ] && echo "true" || echo "false"
```

### Операторы сравнения

```bash
# Строки
[ "$a" = "$b" ]       # Равны
[ "$a" != "$b" ]      # Не равны
[ -z "$a" ]           # Пустая строка
[ -n "$a" ]           # Не пустая строка

# Числа
[ "$a" -eq "$b" ]     # Equal
[ "$a" -ne "$b" ]     # Not equal
[ "$a" -lt "$b" ]     # Less than
[ "$a" -le "$b" ]     # Less or equal
[ "$a" -gt "$b" ]     # Greater than
[ "$a" -ge "$b" ]     # Greater or equal

# Файлы
[ -e file ]           # Существует
[ -f file ]           # Обычный файл
[ -d file ]           # Директория
[ -r file ]           # Readable
[ -w file ]           # Writable
[ -x file ]           # Executable
[ -s file ]           # Размер > 0
[ -L file ]           # Символическая ссылка
[ file1 -nt file2 ]   # file1 новее
[ file1 -ot file2 ]   # file1 старше

# Логические
[ cond1 ] && [ cond2 ]    # AND
[ cond1 ] || [ cond2 ]    # OR
[ ! condition ]           # NOT

# [[ ]] - расширенный синтаксис (bash)
[[ "$str" == pattern* ]]  # Glob matching
[[ "$str" =~ regex ]]     # Regex matching
[[ -n $var && -f $file ]] # && и || внутри
```

### case

```bash
case "$var" in
    start)
        echo "Starting..."
        ;;
    stop|halt)
        echo "Stopping..."
        ;;
    restart)
        echo "Restarting..."
        ;;
    *)
        echo "Unknown command"
        exit 1
        ;;
esac
```

---

## Циклы

### for

```bash
# По списку
for i in 1 2 3 4 5; do
    echo $i
done

# По диапазону
for i in {1..10}; do
    echo $i
done

# С шагом
for i in {0..100..10}; do
    echo $i
done

# C-style
for ((i=0; i<10; i++)); do
    echo $i
done

# По файлам
for file in *.go; do
    echo "Processing $file"
done

# По строкам файла
while IFS= read -r line; do
    echo "$line"
done < file.txt

# По выводу команды
for user in $(cat /etc/passwd | cut -d: -f1); do
    echo $user
done
```

### while/until

```bash
# while
count=0
while [ $count -lt 10 ]; do
    echo $count
    ((count++))
done

# until (пока условие ложно)
until [ $count -eq 0 ]; do
    echo $count
    ((count--))
done

# Бесконечный цикл
while true; do
    echo "Running..."
    sleep 1
done

# break и continue
for i in {1..10}; do
    [ $i -eq 5 ] && continue
    [ $i -eq 8 ] && break
    echo $i
done
```

---

## Функции

```bash
# Определение
function greet() {
    echo "Hello, $1!"
}

# Или
greet() {
    echo "Hello, $1!"
}

# Вызов
greet "World"

# Аргументы
process_args() {
    echo "Function name: $0"
    echo "First arg: $1"
    echo "All args: $@"
    echo "Number of args: $#"
}

# Возврат значения
get_status() {
    if [ -f "$1" ]; then
        return 0    # Success
    else
        return 1    # Failure
    fi
}

if get_status "/etc/passwd"; then
    echo "File exists"
fi

# Возврат строки (через stdout)
get_date() {
    date +%Y-%m-%d
}
today=$(get_date)

# Локальные переменные
calculate() {
    local result=$(( $1 + $2 ))
    echo $result
}
```

---

## Ввод/вывод и перенаправление

```bash
# Стандартные потоки
# 0 = stdin
# 1 = stdout
# 2 = stderr

# Перенаправление
command > file          # stdout в файл (перезапись)
command >> file         # stdout в файл (добавление)
command 2> file         # stderr в файл
command &> file         # stdout и stderr в файл
command > file 2>&1     # То же самое
command 2>&1 | less     # stderr в stdout, затем в pipe

# /dev/null
command > /dev/null     # Игнорировать stdout
command 2> /dev/null    # Игнорировать stderr
command &> /dev/null    # Игнорировать всё

# Ввод
command < file          # stdin из файла

# Here document
cat << EOF
Line 1
Line 2
Variable: $var
EOF

# Here string
grep "pattern" <<< "search in this string"

# Pipe
command1 | command2 | command3
ls -la | grep ".go" | wc -l

# tee - вывод и в файл, и в stdout
command | tee file.log
command | tee -a file.log   # Append
```

---

## Полезные конструкции

### Command substitution

```bash
# Современный синтаксис
files=$(ls -la)
today=$(date +%Y-%m-%d)

# Старый синтаксис (не рекомендуется)
files=`ls -la`
```

### Arithmetic

```bash
# $(( ))
result=$((5 + 3))
((count++))
((count += 5))

# let
let "result = 5 + 3"
let "count++"

# expr (устаревший)
result=$(expr 5 + 3)
```

### Проверка exit code

```bash
if command; then
    echo "Success"
else
    echo "Failed"
fi

# Или
command && echo "Success" || echo "Failed"

# Проверка $?
command
if [ $? -eq 0 ]; then
    echo "Success"
fi
```

---

## Практические примеры

### Деплой скрипт

```bash
#!/bin/bash
set -euo pipefail

APP_NAME="myapp"
DEPLOY_DIR="/opt/$APP_NAME"
BACKUP_DIR="/opt/backups"

log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"
}

die() {
    log "ERROR: $1"
    exit 1
}

# Проверка аргументов
[ $# -lt 1 ] && die "Usage: $0 <version>"
VERSION=$1

log "Deploying $APP_NAME version $VERSION"

# Backup
if [ -d "$DEPLOY_DIR" ]; then
    log "Creating backup..."
    tar -czf "$BACKUP_DIR/${APP_NAME}_$(date +%Y%m%d_%H%M%S).tar.gz" "$DEPLOY_DIR"
fi

# Download
log "Downloading..."
curl -fsSL "https://releases.example.com/${APP_NAME}_${VERSION}.tar.gz" -o /tmp/app.tar.gz \
    || die "Download failed"

# Deploy
log "Deploying..."
mkdir -p "$DEPLOY_DIR"
tar -xzf /tmp/app.tar.gz -C "$DEPLOY_DIR"

# Restart
log "Restarting service..."
systemctl restart "$APP_NAME" || die "Failed to restart"

# Health check
log "Checking health..."
sleep 5
if curl -sf "http://localhost:8080/health" > /dev/null; then
    log "Deployment successful!"
else
    die "Health check failed"
fi
```

### Мониторинг скрипт

```bash
#!/bin/bash

THRESHOLD_CPU=80
THRESHOLD_MEM=90
THRESHOLD_DISK=85

check_cpu() {
    local cpu=$(top -bn1 | grep "Cpu(s)" | awk '{print $2}' | cut -d. -f1)
    if [ "$cpu" -gt "$THRESHOLD_CPU" ]; then
        echo "WARNING: CPU usage is ${cpu}%"
        return 1
    fi
    return 0
}

check_memory() {
    local mem=$(free | grep Mem | awk '{printf "%.0f", $3/$2 * 100}')
    if [ "$mem" -gt "$THRESHOLD_MEM" ]; then
        echo "WARNING: Memory usage is ${mem}%"
        return 1
    fi
    return 0
}

check_disk() {
    while read -r line; do
        local usage=$(echo "$line" | awk '{print $5}' | tr -d '%')
        local mount=$(echo "$line" | awk '{print $6}')
        if [ "$usage" -gt "$THRESHOLD_DISK" ]; then
            echo "WARNING: Disk $mount is ${usage}% full"
        fi
    done < <(df -h | grep -E '^/dev/')
}

main() {
    echo "=== System Health Check ==="
    echo "Date: $(date)"
    echo ""
    
    check_cpu
    check_memory
    check_disk
    
    echo ""
    echo "=== Check Complete ==="
}

main
```

### Обработка логов

```bash
#!/bin/bash

LOG_FILE="${1:-/var/log/app.log}"

echo "=== Log Analysis ==="
echo "File: $LOG_FILE"
echo ""

echo "Total lines: $(wc -l < "$LOG_FILE")"
echo "Errors: $(grep -c "ERROR" "$LOG_FILE")"
echo "Warnings: $(grep -c "WARN" "$LOG_FILE")"
echo ""

echo "=== Top 10 Errors ==="
grep "ERROR" "$LOG_FILE" | \
    sed 's/.*ERROR //' | \
    sort | uniq -c | sort -rn | head -10

echo ""
echo "=== Requests per hour ==="
grep -oE "[0-9]{2}:[0-9]{2}" "$LOG_FILE" | \
    cut -d: -f1 | sort | uniq -c
```

---

## Вопросы на собеседовании

1. **Что делает `set -euo pipefail`?**
   - `-e`: выход при ошибке
   - `-u`: ошибка при неопределённой переменной
   - `-o pipefail`: ошибка в pipe не игнорируется

2. **Разница между `$@` и `$*`?**
   - `$@`: каждый аргумент как отдельное слово
   - `$*`: все аргументы как одна строка
   - В кавычках: `"$@"` сохраняет разделение

3. **Как получить exit code последней команды?**
   ```bash
   echo $?
   ```

4. **Разница между `[ ]` и `[[ ]]`?**
   - `[ ]`: POSIX совместимый, внешняя команда
   - `[[ ]]`: bash built-in, поддерживает regex, glob, &&/||

5. **Как перенаправить stderr в stdout?**
   ```bash
   command 2>&1
   ```

6. **Как выполнить команду в фоне?**
   ```bash
   command &
   nohup command &    # Продолжит после выхода
   ```

7. **Как прочитать файл построчно?**
   ```bash
   while IFS= read -r line; do
       echo "$line"
   done < file.txt
   ```

8. **Что такое subshell?**
   - Дочерний процесс shell
   - Создаётся при `( )`, pipe, `$( )`
   - Изменения переменных не влияют на родителя

9. **Как проверить, что переменная пустая?**
   ```bash
   [ -z "$var" ]     # Пустая
   [ -n "$var" ]     # Не пустая
   ```

10. **Как сделать скрипт идемпотентным?**
    - Проверять состояние перед действием
    - Использовать `mkdir -p`, `ln -sf`
    - Проверять существование файлов/процессов
