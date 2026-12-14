# mm — утилита для анализа дискового пространства Windows

CLI-утилита для анализа использования дискового пространства и управления приложениями в Windows.

## Документация

- [Полная документация (RU)](./docs/ru.md) — подробное описание команд, флагов и примеров использования
- [Full Documentation (EN)](./docs/en.md) — detailed command reference and usage examples

## Быстрый старт

```bash
# Показать установленные приложения
mm apps

# Проанализировать текущую папку
mm folders

# Открыть интерактивный файловый менеджер
mm explore

# Установить mm в PATH
mm install
```

## Сборка

```bash
go build -o mm.exe ./main.go
```
