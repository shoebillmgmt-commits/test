# SeedFinder

Рекурсивный локальный поиск BIP-39 seed phrase в текстовых файлах с валидацией checksum, fuzzy-исправлением опечаток и поддержкой всех стандартных языков BIP-39.

## Возможности

- **Рекурсивный обход** выбранной директории без ограничения глубины
- **Многоязычные wordlist'ы BIP-39**: English, Spanish, French, Italian, Czech, Portuguese, Japanese, Korean, Chinese (Simplified & Traditional)
- **Валидация seed phrase** с проверкой BIP-39 checksum
- **Fuzzy matching** — исправление опечаток (1–2 символа: пропуск, замена, вставка), например `cristal` → `crystal`
- **Разные форматы записи**: через пробел, запятую, точку с запятой, построчно (столбик), нумерованные списки (`1. word`, `1) word`)
- **Извлечение текста** из `.txt`, `.md`, `.rtf`, `.pdf`, `.xls`, `.xlsx`, `.csv`, `.json`, `.xml`, `.html`, `.docx`, `.odt`, `.epub` и др.
- **Параллельная обработка** файлов (worker pool)
- **Результаты** в папке `results/`:
  - `seeds.txt` — только seed phrase (1 строка = 1 seed)
  - `seeds_full.txt` — seed + путь к файлу + язык

## Структура проекта

```
seedfinder/
├── cmd/seedfinder/main.go          # Точка входа CLI
├── internal/
│   ├── mnemonic/                   # BIP-39 словари, fuzzy, валидация
│   │   ├── dictionary.go
│   │   ├── validator.go
│   │   ├── fuzzy.go
│   │   ├── candidates.go
│   │   └── portuguese.go
│   ├── extract/extract.go          # Извлечение текста из файлов
│   ├── scanner/
│   │   ├── scanner.go              # Рекурсивный обход + workers
│   │   └── detector.go             # Поиск seed в тексте
│   └── output/writer.go            # Запись results/
├── go.mod
└── README.md
```

---

## Пошаговый гайд: сборка на Windows

### Шаг 1. Установка Go

1. Откройте https://go.dev/dl/
2. Скачайте установщик для Windows (`.msi`), например **Go 1.24+**
3. Запустите установщик, оставьте путь по умолчанию (`C:\Program Files\Go`)
4. Откройте **PowerShell** или **cmd** и проверьте:

```powershell
go version
```

Должно вывести что-то вроде: `go version go1.24.x windows/amd64`

### Шаг 2. Получение исходного кода

```powershell
cd C:\Users\ВашПользователь\Projects
git clone <URL-репозитория> seedfinder
cd seedfinder\seedfinder
```

Или распакуйте архив с проектом в папку `seedfinder`.

### Шаг 3. Загрузка зависимостей

```powershell
go mod download
go mod tidy
```

### Шаг 4. Сборка (компиляция)

**Вариант A — exe в текущей папке:**

```powershell
go build -o seedfinder.exe .\cmd\seedfinder\
```

**Вариант B — оптимизированная сборка (меньший размер):**

```powershell
go build -ldflags="-s -w" -o seedfinder.exe .\cmd\seedfinder\
```

**Вариант C — сборка для другой ОС (кросс-компиляция с Windows):**

```powershell
# Linux
$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o seedfinder-linux .\cmd\seedfinder\

# macOS
$env:GOOS="darwin"; $env:GOARCH="amd64"; go build -o seedfinder-macos .\cmd\seedfinder\
```

### Шаг 5. Запуск

```powershell
.\seedfinder.exe -path "D:\Documents" -results ".\results" -verbose
```

Примеры:

```powershell
# Сканировать одну папку
.\seedfinder.exe -path "C:\Users\Me\Desktop\backup"

# Сканировать один файл
.\seedfinder.exe -path "C:\notes\wallet.txt"

# Отключить fuzzy-поиск (только точные совпадения)
.\seedfinder.exe -path "D:\data" -fuzzy=false

# Больше workers для SSD
.\seedfinder.exe -path "D:\data" -workers 16
```

### Шаг 6. Результаты

После завершения в папке `results\`:

| Файл | Содержимое |
|------|------------|
| `seeds.txt` | Только seed phrase, по одной на строку |
| `seeds_full.txt` | `seed \| путь_к_файлу \| lang=english [corrected]` |

---

## Параметры CLI

| Флаг | По умолчанию | Описание |
|------|--------------|----------|
| `-path` | *(обязательный)* | Путь к файлу или директории для сканирования |
| `-results` | `results` | Папка для сохранения результатов |
| `-workers` | CPU count | Число параллельных worker'ов |
| `-max-file-mb` | `100` | Пропускать файлы больше N МБ |
| `-fuzzy` | `true` | Включить исправление опечаток |
| `-max-dist` | `2` | Макс. расстояние Levenshtein для fuzzy |
| `-verbose` | `false` | Подробный вывод в stderr |

---

## Разработка и тесты

```powershell
# Запуск тестов
go test ./...

# Запуск без сборки exe
go run .\cmd\seedfinder\ -path .\testdata -verbose
```

---

## Как работает поиск

1. **Обход** — `filepath.WalkDir` рекурсивно обходит все файлы (пропускает `.git`, `node_modules`, `results`)
2. **Извлечение текста** — по расширению файла выбирается парсер (PDF, RTF, Excel, ZIP/XML для docx и т.д.)
3. **Токенизация** — текст разбивается по разделителям; обрабатываются построчные и нумерованные форматы
4. **Sliding window** — окна размером 12/15/18/21/24 слов проверяются на валидность
5. **Fuzzy + checksum** — для каждого слова ищутся кандидаты из BIP-39 словаря; комбинации проверяются по checksum SHA-256
6. **Дедупликация** — уникальные seed сохраняются в `results/`

---

## Требования

- Go 1.24+
- Windows 10/11 (или Linux/macOS)
- Достаточно RAM для параллельной обработки (рекомендуется 4+ GB)

## Лицензия

MIT
