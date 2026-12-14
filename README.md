# windisk — утилита для анализа дискового пространства Windows

CLI-утилита для анализа использования дискового пространства и управления приложениями в Windows.

## Документация

- [Полная документация (RU)](./docs/ru.md) — подробное описание команд, флагов и примеров использования
- [Full Documentation (EN)](./docs/en.md) — detailed command reference and usage examples

## Быстрый старт

```bash
# Показать установленные приложения
windisk apps

# Проанализировать текущую папку
windisk folders

# Открыть интерактивный файловый менеджер
windisk explore

# Установить windisk в PATH
windisk install
```

## Сборка

```bash
go build -o windisk.exe ./main.go
```
