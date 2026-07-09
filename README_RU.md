<p align="right">
  <a href="README.md">🇬🇧 English</a> | <strong>🇷🇺 Русская версия</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" />
  <img src="https://img.shields.io/badge/CLI-Powered-blue?style=for-the-badge&logo=gnubash" />
  <img src="https://img.shields.io/badge/Languages-EN%20|%20RU-purple?style=for-the-badge" />
</p>

<h1 align="center">🌊 fflow</h1>
<p align="center">
  <b>Высокопроизводительный движок на базе DAG для обработки файлов и ETL-конвейеров.</b><br>
  <i>Молниеносный параллельный обход директорий, потоковая передача с памятью $O(1)$ и мощная автоматизация.</i>
</p>

---

## 📖 Оглавление
- [✨ Ключевые особенности и архитектура](#-ключевые-особенности-и-архитектура)
- [🚀 Установка](#-установка)
- [⚡ Быстрый старт](#-быстрый-старт)
- [🌐 Глобальные фильтры и флаги](#-глобальные-фильтры-и-флаги)
- [🛠 Обзор команд](#-обзор-команд)
- [🔄 Глубокое погружение: DAG Flow конвейеры](#-глубокое-погружение-dag-flow-конвейеры)
- [📄 Глубокое погружение: Генерация PDF](#-глубокое-погружение-генерация-pdf)
- [🌍 Локализация](#-локализация)
- [📂 Документация](#-документация)

---

## ✨ Ключевые особенности и архитектура

Ядро `fflow` было полностью переработано и теперь представляет собой высокопроизводительную систему корпоративного уровня для управления файлами и ETL-процессов.

- **🚀 Движок выполнения DAG**: Нагрузки оркестрируются как Направленный Ациклический Граф (DAG) для обеспечения максимальной параллельности. Зависимости узлов (`depends_on`) и условная логика (`run_condition`) позволяют строить сложнейшие конвейеры.
- **⚡ Пул горутин ants**: Массовое распараллеливание I/O операций с использованием высокооптимизированного пула горутин `ants`, что предотвращает избыточное создание потоков ОС.
- **📈 Потоковая передача с $O(1)$ памятью**: Сетевые команды (`upload`, `download`) работают с фиксированным объемом памяти, гарантируя стабильность при передаче многогигабайтных и терабайтных датасетов. Включает надежные механизмы Exponential Backoff (экспоненциальной задержки) и повторных попыток.
- **🗜️ Интеграция с klauspost/compress**: Использование передовой библиотеки `klauspost/compress` для сжатия. Легко задействует алгоритм Zstandard (zst), напрямую преобразуя уровни сжатия 1-9 в профили Zstandard для достижения идеального баланса скорости и степени сжатия.
- **📡 Удаленная оркестрация конфигов**: Загрузка определений DAG в формате YAML напрямую из сети (`http/https`) с использованием кастомных заголовков запросов для бесшовной автоматизации удаленных ETL-задач.
- **📄 Продвинутый генератор PDF**: Преобразование исходного кода, Markdown, CSV-таблиц и изображений в красиво оформленные PDF-документы с готовыми локализованными пресетами.

---

## 🚀 Установка

### Из исходного кода
Требуется **Go 1.26** или выше.

```bash
git clone https://github.com/baibeicha/fflow.git
cd fflow
go build -o fflow ./cmd/fflow
# Переместите в ваш PATH (Linux/macOS)
sudo mv fflow /usr/local/bin/ 
```

### Go Install
```bash
go install github.com/baibeicha/fflow/cmd/fflow@latest
```

---

## ⚡ Быстрый старт

**1. Проанализировать директорию и отсортировать по размеру:**
```bash
fflow info ./my_project --sort-by size:desc
```

**2. Скачать удаленные артефакты и выполнить inline flow конвейер:**
```bash
fflow flow -c "download --url 'https://example.com/data.csv' -d ./tmp ; compress --format zst --level 3 --output data.zst"
```

**3. Сгенерировать PDF из исходного кода Go:**
```bash
fflow pdf -e .go --preset SourceCode --lang ru -o codebase.pdf
```

**4. Выполнить удаленный файл конфигурации DAG:**
```bash
fflow flow -f https://my-internal-server.com/configs/etl-pipeline.yaml --header "Authorization: Bearer $TOKEN"
```

---

## 🌐 Глобальные фильтры и флаги

Почти все команды `fflow` поддерживают мощный набор глобальных фильтров, чтобы точно нацеливаться на нужные файлы.

| Флаг | Коротко | Описание | Пример |
| :--- | :---: | :--- | :--- |
| `--path` | `-p` | Целевые директории (через запятую или несколько флагов). | `-p ./src,./docs` |
| `--recursive` | `-r` | Рекурсивный обход поддиректорий. | `-r` |
| `--extensions` | `-e` | Фильтр по расширениям файлов. | `-e .go,.md,.txt` |
| `--blacklist` | | Исключить конкретные файлы или директории. | `--blacklist node_modules,.git` |
| `--min-size` | | Минимальный размер (поддерживает `b, kb, mb, gb, tb, pb`). | `--min-size 1mb` |
| `--max-size` | | Максимальный размер файла. | `--max-size 500kb` |
| `--sort-by` | | Сортировка. Формат: `field:order`. | `--sort-by size:desc,name:asc` |
| `--quiet` | `-q` | Отключить UI, прогресс-бары и цвета. | `-q` |
| `--verbose` | `-v` | Включить подробное (verbose) логирование. | `-v` |

---

## 🛠 Обзор команд

| Команда | Описание | Документация                                                  |
| :--- | :--- |:---------------------------------------------------------------|
| **`flow`** | Выполнение многошаговых DAG ETL конвейеров. | [docs/commands/flow_RU.md](docs/commands/flow_RU.md)                 |
| **`download`** | Быстрое параллельное скачивание файлов с памятью $O(1)$. | [docs/commands/network_RU.md](docs/commands/network_RU.md)                 |
| **`upload`** | Эффективная потоковая загрузка файлов на удаленный сервер. | [docs/commands/network_RU.md](docs/commands/network_RU.md)                 |
| **`compress`** | Быстрая многопоточная архивация (zst, tar, zip). | [docs/commands/compress-extract_RU.md](docs/commands/compress-extract_RU.md)                 |
| **`extract`** | Параллельная быстрая распаковка архивов. | [docs/commands/compress-extract_RU.md](docs/commands/compress-extract_RU.md)                 |
| **`info`** | Анализ директорий, вычисление размеров и вывод файлов. | [docs/commands/info_RU.md](docs/commands/info_RU.md)                 |
| **`stats`** | Подсчет строк, слов и символов в множестве файлов. | [docs/commands/stats-merge_RU.md](docs/commands/stats-merge_RU.md)   |
| **`merge`** | Объединение файлов с настраиваемыми разделителями. | [docs/commands/stats-merge_RU.md](docs/commands/stats-merge_RU.md)   |
| **`pdf`** | Генерация настраиваемых PDF из кода, текста и таблиц. | [docs/commands/pdf_RU.md](docs/commands/pdf_RU.md)                   |
| **`copy`** | Копирование файлов в одно или несколько мест. | [docs/commands/copy-move_RU.md](docs/commands/copy-move_RU.md)       |
| **`move`** | Перемещение файлов с разрешением конфликтов. | [docs/commands/copy-move_RU.md](docs/commands/copy-move_RU.md)       |
| **`delete`** | Безопасное удаление файлов по фильтрам. | [docs/commands/delete_RU.md](docs/commands/delete_RU.md)             |
| **`rename`** | Массовое переименование, префиксы, суффиксы. | [docs/commands/rename-ext_RU.md](docs/commands/rename-ext_RU.md)     |
| **`ext`** | Массовое изменение расширений файлов. | [docs/commands/rename-ext_RU.md](docs/commands/rename-ext_RU.md)     |
| **`zip`** | *(Legacy)* Однопоточная архивация zip. Оставлено для обратной совместимости. Используйте `compress`. | [docs/commands/zip-cmd_RU.md](docs/commands/zip-cmd_RU.md)           |
| **`cmd`** | Выполнение shell-команд для каждого файла. | [docs/commands/zip-cmd_RU.md](docs/commands/zip-cmd_RU.md)           |
| **`locale`** | Переключение языка интерфейса (`en` или `ru`). | [docs/commands/localization_RU.md](docs/commands/localization_RU.md) |

---

## 🔄 Глубокое погружение: DAG Flow конвейеры

Команда `flow` оркестрирует процессы в виде Направленного Ациклического Графа (DAG) для параллельного и условного выполнения узлов.

### 1. YAML DAG Конфигурации
Используйте YAML для бесшовного управления глубокими ETL-процессами локально или удаленно.

```yaml
env:
  ETL_ENDPOINT: "https://api.example.com/ingest"

nodes:
  - id: extract_logs
    steps:
      - action: extract
        args:
          dest: "./raw_logs"
          conflict: "rename"

  - id: compress_payloads
    depends_on: ["extract_logs"]
    steps:
      - action: compress
        args:
          format: "zst"
          level: "9" # Изящно мапится в zstd.SpeedBestCompression
          output: "./processed/data.zst"

  - id: upload_metrics
    depends_on: ["compress_payloads"]
    run_condition: "success"
    steps:
      - action: upload
        args:
          url: "${ETL_ENDPOINT}"
          method: "PUT"
          retries: "5"
```
Запуск этой конфигурации:
```bash
fflow flow -f ./pipeline.yaml
# Или удаленно:
fflow flow -f https://internal.dev/pipeline.yaml -H "Auth: XYZ"
```

*(Подробнее о CLI, inline-строках и YAML см. в [docs/commands/flow_RU.md](docs/commands/flow_RU.md)).*

---

## 📄 Глубокое погружение: Генерация PDF

`fflow pdf` — это полноценный генератор документов, применяющий профессиональные типографские правила к коду, Markdown и CSV.

### 🎨 Встроенные пресеты
Используйте флаг `--preset` для применения сложных настроек в один клик.

| Имя пресета | Ключевые характеристики |
| :--- | :--- |
| `AcademicReport` | 14pt Arial, поля 20мм, правильные подписи таблиц/рисунков. |
| `ScientificArticle`| Строгое оформление (ВАК/РИНЦ), подписи справа, шрифт 12pt. |
| `SourceCode` | 9pt Courier, серый фон, минимальные отступы. |
| `Cheatsheet` | Максимальная плотность данных, шрифт 6pt. |

*(Смотрите полный список из 40+ флагов для PDF в [docs/commands/pdf_RU.md](docs/commands/pdf_RU.md)).*

---

## 🌍 Локализация

`fflow` поставляется с бесшовной поддержкой i18n (интернационализация). Элементы UI, ошибки и PDF автоматически переключаются.

**Переключить на русский:**
```bash
fflow locale ru
```
**Переключить на английский:**
```bash
fflow locale en
```

---

## 📂 Документация

Обратитесь к каталогу `/docs` для исчерпывающих объяснений компонентов, флагов и архитектурных особенностей.

- **[DAG Flow Автоматизация](docs/commands/flow_RU.md)**
- **[Глобальные флаги и сортировка](docs/global-flags_RU.md)**
- **[Движок генерации PDF](docs/commands/pdf_RU.md)**
- **[Файловые операции IO](docs/commands/copy-move_RU.md)**
- **[Архивация (Сжатие/Распаковка)](docs/commands/compress-extract_RU.md)**
- **[Сетевые операции (Download/Upload)](docs/commands/network_RU.md)**
- **[Архивация Legacy и системные команды](docs/commands/zip-cmd_RU.md)**
- **[Текст и статистика](docs/commands/stats-merge_RU.md)**

---
<p align="center">
  <b>Спроектировано с ❤️ и Go.</b>
</p>
