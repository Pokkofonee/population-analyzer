# population-analyzer (ЛР № 4, варіант 9)

CLI-утиліта на Go для аналізу річного населення країни (діапазон: **500–100000 тис. осіб**) із підтримкою режимів `online` та `offline`, збереження даних у JSON та генерації самодостатнього HTML-звіту.

## Структура проєкту

- `main.go` — CLI-інтерфейс (`analyze`, `help`, `version`), розбір прапорців, режими `online`/`offline`.
- `storage.go` — серіалізація та строге завантаження JSON (ліміт 1 МіБ, перевірка схеми й варіанта, захист від перезапису через `os.O_CREATE | os.O_EXCL`).
- `report.go` — модель представлення та рендеринг HTML через `html/template`.
- `report.tmpl.html` — самодостатній HTML-шаблон із вбудованим CSS.
- `analyzer/` — предметний пакет ЛР № 3 (валідація, статистика, категорії, повтори) і тести.
- `main_test.go` — тести режимів, JSON-валідації, ліміту 1 МіБ, захисту від перезапису та HTML-екранування.
- `testdata/` — приклади некоректних JSON-файлів для демонстрації відмови.

## JSON-контракт (`dataset.json`)

| Поле | Тип | Опис |
|---|---|---|
| `schemaVersion` | `int` | Версія схеми (завжди `1`). |
| `variant` | `int` | Номер варіанта (`9`). |
| `subject` | `string` | Назва країни (до 100 символів). |
| `unit` | `string` | Одиниця вимірювання (`thousands` або `persons`). |
| `source` | `string` | Походження даних (`generator`). |
| `observedAt` | `string` | Час отримання набору у форматі RFC 3339 із часовим поясом. |
| `seed` | `*int64` | Необов'язковий seed (відсутнє поле відрізняється від `0`). |
| `values` | `[]int` | Вихідні значення (5–100 шт., 500–100000) зі збереженням порядку й повторів. |

## Команди запуску (PowerShell)

```powershell
# 1. Збірка (перед здачею та комітом видаліть analyzer.exe)
go build -o analyzer.exe .

# 2. Online-режим зі збереженням JSON
.\analyzer.exe analyze --mode online --count 10 --subject "Ukraine" --seed 42 --save dataset.json

# 3. Offline-режим із типового dataset.json
.\analyzer.exe analyze --mode offline

# 4. Offline-режим із явним входом та генерацією HTML-звіту
.\analyzer.exe analyze --mode offline --input dataset.json --report report-offline.html

# 5. Перегляд звіту у браузері
Start-Process .\report-offline.html
