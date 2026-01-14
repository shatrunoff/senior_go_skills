# Git для Senior разработчика

## Архитектура Git

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Git Architecture                             │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Working Directory    Staging Area (Index)    Local Repository     │
│   ┌─────────────┐      ┌─────────────┐        ┌─────────────┐       │
│   │             │      │             │        │             │       │
│   │  Файлы     │─────▶│   Staged    │───────▶│   Commits   │       │
│   │  проекта   │ add  │   changes   │ commit │   history   │       │
│   │             │      │             │        │             │       │
│   └─────────────┘      └─────────────┘        └──────┬──────┘       │
│          ▲                                           │              │
│          │                                           │ push         │
│          │ checkout                                  ▼              │
│          │                                   ┌─────────────┐        │
│          └───────────────────────────────────│   Remote    │        │
│                         pull/fetch           │ Repository  │        │
│                                              └─────────────┘        │
└─────────────────────────────────────────────────────────────────────┘
```

## Git Objects

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Git Objects                                  │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│   Blob          Tree           Commit          Tag                  │
│   ┌─────┐      ┌─────┐        ┌─────┐        ┌─────┐               │
│   │file │      │dir  │        │     │        │     │               │
│   │cont-│      │list-│        │tree │        │comm-│               │
│   │ent  │      │ing  │        │parent        │it   │               │
│   └─────┘      └─────┘        │author        │msg  │               │
│                               │message       └─────┘               │
│   Содержимое   Директория     └─────┘        Метка                 │
│   файла        (имена+blob)   Снимок         для commit            │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Базовые команды

### Настройка

```bash
# Глобальная конфигурация
git config --global user.name "Name"
git config --global user.email "email@example.com"
git config --global core.editor "vim"
git config --global init.defaultBranch main

# Просмотр
git config --list
git config --global --list
git config user.name

# Алиасы
git config --global alias.co checkout
git config --global alias.br branch
git config --global alias.ci commit
git config --global alias.st status
git config --global alias.lg "log --oneline --graph --all"
```

### Создание репозитория

```bash
git init                    # Новый репозиторий
git init --bare             # Bare репозиторий (для сервера)
git clone url               # Клонировать
git clone url dirname       # В указанную директорию
git clone --depth 1 url     # Shallow clone (только последний commit)
```

### Базовый workflow

```bash
# Статус
git status
git status -s               # Короткий формат

# Добавление в staging
git add file
git add .                   # Все файлы
git add -A                  # Все (включая удалённые)
git add -p                  # Интерактивно (по частям)

# Commit
git commit -m "message"
git commit -am "message"    # add + commit (только tracked)
git commit --amend          # Изменить последний commit
git commit --amend --no-edit # Без изменения сообщения

# Просмотр изменений
git diff                    # Working dir vs staging
git diff --staged           # Staging vs last commit
git diff HEAD               # Working dir vs last commit
git diff branch1..branch2   # Между ветками
git diff commit1..commit2   # Между коммитами
```

---

## Ветки (Branches)

```bash
# Просмотр
git branch                  # Локальные
git branch -r               # Remote
git branch -a               # Все
git branch -v               # С последним commit
git branch --merged         # Слитые в текущую
git branch --no-merged      # Не слитые

# Создание
git branch name
git checkout -b name        # Создать и переключиться
git switch -c name          # То же (новый синтаксис)

# Переключение
git checkout branch
git switch branch           # Новый синтаксис

# Удаление
git branch -d name          # Если слита
git branch -D name          # Принудительно
git push origin --delete name # Remote

# Переименование
git branch -m old new
git branch -m new           # Текущую ветку
```

### Branching стратегии

```
┌─────────────────────────────────────────────────────────────────────┐
│                      Git Flow                                        │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  main ────●────────────●────────────●────────────●──────▶           │
│            \          /              \          /                    │
│  release    \────●───/                \────●───/                    │
│              \      /                  \      /                      │
│  develop ─────●────●────●────●────●────●────●────●──────▶           │
│                \  /      \  /                                        │
│  feature        ●         ●                                          │
│                                                                      │
├─────────────────────────────────────────────────────────────────────┤
│                      Trunk-Based Development                         │
├─────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  main ────●────●────●────●────●────●────●────●────●──────▶          │
│            \  /      \  /      \  /                                  │
│  feature    ●         ●         ●    (короткоживущие)               │
│                                                                      │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Merge и Rebase

### Merge

```bash
git checkout main
git merge feature           # Merge feature в main

# Типы merge
# Fast-forward: если main не изменился
# 3-way merge: создаёт merge commit

git merge --no-ff feature   # Всегда создавать merge commit
git merge --squash feature  # Объединить все commits в один
git merge --abort           # Отменить merge при конфликте
```

### Rebase

```bash
git checkout feature
git rebase main             # Перенести feature на main

# Interactive rebase
git rebase -i HEAD~3        # Последние 3 коммита
git rebase -i main          # От main

# Команды в interactive rebase:
# pick   - использовать commit
# reword - изменить сообщение
# edit   - остановиться для изменений
# squash - объединить с предыдущим
# fixup  - squash без сообщения
# drop   - удалить commit

git rebase --abort          # Отменить
git rebase --continue       # Продолжить после разрешения конфликта
```

### Merge vs Rebase

| Аспект | Merge | Rebase |
|--------|-------|--------|
| История | Сохраняет всю историю | Линейная история |
| Merge commits | Создаёт | Не создаёт |
| Конфликты | Один раз | Может быть несколько |
| Shared branches | Безопасно | ОПАСНО! |
| Читаемость | Сложнее | Проще |

**Золотое правило:** Никогда не rebase публичные ветки!

---

## Разрешение конфликтов

```bash
# При конфликте
git status                  # Показывает конфликтующие файлы

# Файл с конфликтом:
<<<<<<< HEAD
текущие изменения
=======
входящие изменения
>>>>>>> feature

# Разрешение
# 1. Отредактировать файл
# 2. git add file
# 3. git commit (для merge) или git rebase --continue

# Инструменты
git mergetool               # Визуальный инструмент

# Выбрать версию
git checkout --ours file    # Наша версия
git checkout --theirs file  # Их версия
```

---

## Remote

```bash
# Просмотр
git remote -v
git remote show origin

# Добавление
git remote add origin url
git remote add upstream url

# Изменение
git remote set-url origin new-url
git remote rename old new
git remote remove name

# Fetch и Pull
git fetch                   # Скачать без merge
git fetch --all             # Все remotes
git fetch --prune           # Удалить удалённые remote ветки

git pull                    # fetch + merge
git pull --rebase           # fetch + rebase
git pull origin main

# Push
git push
git push origin main
git push -u origin main     # Установить upstream
git push --force            # Принудительно (ОПАСНО!)
git push --force-with-lease # Безопаснее (проверяет remote)
git push --tags             # Отправить теги
```

---

## История и поиск

### Log

```bash
git log
git log --oneline
git log --oneline --graph --all
git log -n 10               # Последние 10
git log --since="2024-01-01"
git log --author="Name"
git log --grep="fix"        # По сообщению
git log -S "function"       # По изменениям (pickaxe)
git log -p                  # С diff
git log --stat              # Со статистикой
git log file                # История файла
git log --follow file       # С переименованиями

# Форматирование
git log --pretty=format:"%h %an %s"
git log --pretty=format:"%h %ad %s" --date=short
```

### Blame и Show

```bash
git blame file              # Кто изменял каждую строку
git blame -L 10,20 file     # Строки 10-20

git show commit             # Показать commit
git show commit:file        # Файл в commit
git show HEAD~2             # 2 коммита назад
```

### Поиск

```bash
git grep "pattern"          # Поиск в файлах
git grep -n "pattern"       # С номерами строк
git grep "pattern" branch   # В конкретной ветке

git bisect start            # Бинарный поиск бага
git bisect bad              # Текущий commit плохой
git bisect good v1.0        # v1.0 был хороший
# Git будет переключать commits
git bisect good/bad         # Отмечаем каждый
git bisect reset            # Завершить
```

---

## Отмена изменений

### Working directory

```bash
git checkout -- file        # Отменить изменения в файле
git restore file            # Новый синтаксис
git checkout .              # Все файлы
```

### Staging area

```bash
git reset HEAD file         # Убрать из staging
git restore --staged file   # Новый синтаксис
git reset HEAD              # Все файлы
```

### Commits

```bash
# Reset (изменяет историю!)
git reset --soft HEAD~1     # Убрать commit, сохранить в staging
git reset --mixed HEAD~1    # Убрать commit, сохранить в working dir (default)
git reset --hard HEAD~1     # Убрать commit и все изменения

# Revert (создаёт новый commit)
git revert commit           # Отменить конкретный commit
git revert HEAD             # Отменить последний
git revert -n commit        # Без автокоммита
git revert HEAD~3..HEAD     # Диапазон
```

### Reset vs Revert

| Аспект | Reset | Revert |
|--------|-------|--------|
| История | Изменяет | Добавляет новый commit |
| Shared branches | ОПАСНО | Безопасно |
| Использование | Локальные изменения | Публичные ветки |

---

## Stash

```bash
git stash                   # Сохранить изменения
git stash push -m "message" # С сообщением
git stash -u                # Включая untracked
git stash -a                # Включая ignored

git stash list              # Список
git stash show              # Показать изменения
git stash show -p           # С diff

git stash pop               # Применить и удалить
git stash apply             # Применить без удаления
git stash apply stash@{2}   # Конкретный stash

git stash drop              # Удалить последний
git stash drop stash@{2}    # Конкретный
git stash clear             # Удалить все
```

---

## Tags

```bash
# Создание
git tag v1.0.0              # Lightweight tag
git tag -a v1.0.0 -m "msg"  # Annotated tag (рекомендуется)
git tag -a v1.0.0 commit    # На конкретный commit

# Просмотр
git tag
git tag -l "v1.*"
git show v1.0.0

# Push
git push origin v1.0.0
git push origin --tags      # Все теги

# Удаление
git tag -d v1.0.0           # Локально
git push origin --delete v1.0.0 # Remote
```

---

## Cherry-pick

```bash
git cherry-pick commit      # Применить commit к текущей ветке
git cherry-pick commit1 commit2 # Несколько
git cherry-pick A..B        # Диапазон (не включая A)
git cherry-pick -n commit   # Без автокоммита
git cherry-pick --abort     # Отменить
git cherry-pick --continue  # После разрешения конфликта
```

---

## Reflog (спасение)

```bash
git reflog                  # История всех действий
git reflog show branch

# Восстановление
git checkout HEAD@{2}       # Вернуться к состоянию
git branch recovered HEAD@{2} # Создать ветку
git reset --hard HEAD@{2}   # Восстановить

# Reflog хранится ~90 дней
```

---

## Worktree

```bash
# Несколько working directories для одного репозитория
git worktree add ../hotfix hotfix-branch
git worktree add ../feature -b new-feature

git worktree list
git worktree remove ../hotfix
```

---

## Submodules

```bash
# Добавление
git submodule add url path

# Клонирование с submodules
git clone --recurse-submodules url
git submodule update --init --recursive

# Обновление
git submodule update --remote

# Удаление
git submodule deinit path
git rm path
rm -rf .git/modules/path
```

---

## Hooks

```bash
# .git/hooks/
pre-commit      # Перед commit
prepare-commit-msg
commit-msg      # Проверка сообщения
post-commit
pre-push        # Перед push
pre-rebase
post-merge
```

### Пример pre-commit

```bash
#!/bin/bash
# .git/hooks/pre-commit

# Запуск линтера
golangci-lint run
if [ $? -ne 0 ]; then
    echo "Lint failed"
    exit 1
fi

# Запуск тестов
go test ./...
if [ $? -ne 0 ]; then
    echo "Tests failed"
    exit 1
fi
```

### Husky / pre-commit (инструменты)

```yaml
# .pre-commit-config.yaml
repos:
  - repo: local
    hooks:
      - id: golangci-lint
        name: golangci-lint
        entry: golangci-lint run
        language: system
        types: [go]
```

---

## .gitignore

```gitignore
# Бинарники
*.exe
*.dll
*.so
*.dylib
bin/
dist/

# Go
*.test
go.work

# IDE
.idea/
.vscode/
*.swp

# OS
.DS_Store
Thumbs.db

# Env
.env
.env.local
*.env

# Logs
*.log
logs/

# Dependencies
vendor/
node_modules/

# Паттерны
**/temp/        # В любой директории
!important.log  # Исключение из игнора
```

---

## Полезные команды

```bash
# Очистка
git clean -n                # Показать что будет удалено
git clean -f                # Удалить untracked файлы
git clean -fd               # + директории
git clean -fdx              # + ignored файлы

# Архив
git archive --format=zip HEAD > archive.zip
git archive --format=tar.gz --prefix=project/ HEAD > project.tar.gz

# Статистика
git shortlog -sn            # Commits по авторам
git log --format='%aN' | sort | uniq -c | sort -rn

# Размер репозитория
git count-objects -vH
git gc                      # Garbage collection
```

---

## Вопросы на собеседовании

### Базовые

1. **Разница между git merge и git rebase?**
   - Merge: сохраняет историю, создаёт merge commit
   - Rebase: линейная история, переписывает commits
   - Rebase нельзя использовать для публичных веток

2. **Что такое staging area (index)?**
   - Промежуточная область между working dir и repository
   - Позволяет выбирать что включить в commit
   - `git add` добавляет в staging

3. **Разница между git reset и git revert?**
   - Reset: изменяет историю, удаляет commits
   - Revert: создаёт новый commit, отменяющий изменения
   - Revert безопасен для публичных веток

4. **Что делает git fetch vs git pull?**
   - Fetch: скачивает изменения без merge
   - Pull: fetch + merge (или rebase с --rebase)

5. **Как отменить последний commit?**
   ```bash
   git reset --soft HEAD~1   # Сохранить изменения
   git reset --hard HEAD~1   # Удалить изменения
   git revert HEAD           # Безопасно для публичных
   ```

### Продвинутые

6. **Что такое detached HEAD?**
   - HEAD указывает на commit, а не на ветку
   - Происходит при checkout на commit/tag
   - Новые commits могут быть потеряны

7. **Как найти commit, который сломал код?**
   ```bash
   git bisect start
   git bisect bad
   git bisect good v1.0
   # Git бинарным поиском найдёт проблемный commit
   ```

8. **Что такое reflog и когда он полезен?**
   - История всех изменений HEAD
   - Позволяет восстановить "потерянные" commits
   - Хранится ~90 дней

9. **Как объединить несколько commits в один?**
   ```bash
   git rebase -i HEAD~3
   # Отметить commits как squash
   ```

10. **Что такое fast-forward merge?**
    - Когда target ветка не изменилась
    - Просто перемещает указатель
    - Не создаёт merge commit

11. **Как перенести commit в другую ветку?**
    ```bash
    git cherry-pick commit
    ```

12. **Что делает git stash?**
    - Сохраняет незакоммиченные изменения
    - Позволяет переключиться на другую ветку
    - `git stash pop` восстанавливает

13. **Разница между --force и --force-with-lease?**
    - --force: перезаписывает remote без проверки
    - --force-with-lease: проверяет, что remote не изменился
    - --force-with-lease безопаснее

14. **Как работает git blame?**
    - Показывает кто и когда изменил каждую строку
    - Полезно для понимания истории кода

15. **Что такое Git Flow?**
    - Branching модель
    - main, develop, feature, release, hotfix ветки
    - Подходит для релизных циклов

16. **Что такое Trunk-Based Development?**
    - Все работают в main
    - Короткоживущие feature ветки
    - Частые мелкие commits
    - Feature flags для незавершённого кода

17. **Как удалить файл из истории Git?**
    ```bash
    git filter-branch --force --index-filter \
      'git rm --cached --ignore-unmatch path/to/file' HEAD
    # Или использовать BFG Repo-Cleaner
    ```

18. **Что такое shallow clone?**
    ```bash
    git clone --depth 1 url
    ```
    - Клонирует только последний commit
    - Уменьшает размер и время
    - Ограничивает историю

19. **Как настроить Git hooks?**
    - Скрипты в .git/hooks/
    - pre-commit, pre-push, commit-msg
    - Husky, pre-commit для управления

20. **Как разрешить конфликт при rebase?**
    ```bash
    # 1. Разрешить конфликт в файле
    # 2. git add file
    # 3. git rebase --continue
    # Или git rebase --abort для отмены
    ```
