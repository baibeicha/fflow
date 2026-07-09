# 🔄 Команда Flow: ETL-конвейеры на базе DAG

Команда `flow` в утилите `fflow` — это высокопроизводительный движок оркестрации, предназначенный для обработки сложных Направленных Ациклических Графов (DAG) в задачах файловых операций и ETL.

Опираясь на высокооптимизированный пул горутин `ants`, конвейер выполняет узлы параллельно, строго соблюдая зависимости (`depends_on`) и условия выполнения (`run_condition`). Сетевые шаги обеспечивают потоковую передачу данных с затратами памяти $O(1)$, механизм Exponential Backoff и автоматические повторы.

---

## 🚀 Режимы выполнения

`fflow flow` можно запускать двумя способами:
1. **YAML DAG Конфигурации**: Для продвинутых ETL топологий. Поддерживается удаленная загрузка по HTTP/HTTPS.
2. **Inline (Встроенное) выполнение**: Для быстрых, линейных конвейеров на лету.

### Выполнение конфигурации YAML DAG
```bash
# Локальный конфиг
fflow flow -f ./etl-pipeline.yaml

# Удаленный конфиг с кастомными заголовками для авторизации
fflow flow -f https://internal.dev/configs/etl.yaml -H "Authorization: Bearer $TOKEN" --env
```

### Линейное Inline выполнение
Шаги разделяются точкой с запятой `;`. Результат одного шага передается как входные данные следующему.
```bash
fflow flow -c "download --url 'https://data.com/dump.csv' -d ./tmp ; compress --format zst --level 9 --output dump.zst"
```

---

## 🏗️ Архитектура DAG и схема YAML

Файл конфигурации полностью определяет поведение и топологию графа.

### Общая структура
```yaml
env:
  # Глобальные переменные, инжектируемые в контекст выполнения
  TARGET_DIR: "./processed"
  API_KEY: "secret"

nodes:
  # Узел (node) представляет собой единицу исполнения внутри DAG
  - id: step_extract
    depends_on: [] # Узлы, которые должны завершиться до старта этого узла
    run_condition: "always" # Условия: "always", "success", "failure"
    steps:
      - action: extract
        args: ...
```

---

## 🛠️ Детальный разбор шагов конвейера

Каждый узел состоит из шагов (`steps`). Шаг выполняет конкретное действие над `FlowContext`. Аргументы передаются в виде пар ключ-значение (`args`). Поддерживается интерполяция переменных через `${VAR_NAME}`.

### 1. `download` - Параллельное скачивание по сети
Скачивает файлы с использованием продвинутой конкурентности, HTTP Range запросов и $O(1)$ памятью на файл.

```yaml
- action: download
  args:
    url: "https://api.example.com/data1.csv,https://api.example.com/data2.csv"
    dest: "./downloads"
    method: "GET"
    retries: "3"
    retry_delay: "2s"
    timeout: "60s"
    headers: "Authorization: Bearer ${API_KEY}"
```

### 2. `upload` - Потоковая загрузка ($O(1)$ память)
Стримит файлы из `FlowContext` на удаленный эндпоинт без избыточного потребления оперативной памяти, что критично для гигабайтных файлов.

```yaml
- action: upload
  args:
    url: "https://api.example.com/ingest"
    method: "PUT"
    retries: "5"
    retry_delay: "5s"
    timeout: "120s"
    headers: "X-Custom-Auth: ${API_KEY}"
```

### 3. `compress` - Сжатие Zstandard/Zip
Использует `klauspost/compress` для максимальной пропускной способности. Форматы: `zst`, `zip`, `tar`, `tar.zst`.

При использовании формата `zst`, аргумент `level` напрямую транслируется в константы скорости Zstandard:
- `1-3` или `fast`: `zstd.SpeedFastest`
- `4-6` или `default`: `zstd.SpeedDefault`
- `7-8`: `zstd.SpeedBetterCompression`
- `9` или `best`: `zstd.SpeedBestCompression`

```yaml
- action: compress
  args:
    format: "zst"
    level: "9"
    output: "${TARGET_DIR}/archive.zst"
```

### 4. `extract` - Распаковка архивов
Извлекает поддерживаемые архивы (`zip`, `tar`, `tar.zst`, `zst`) в указанную директорию и передает распакованные файлы в следующий шаг.

```yaml
- action: extract
  args:
    dest: "./unpacked"
    conflict: "rename" # Опции: "overwrite", "skip", "rename"
    recursive: "true"
    delete_source: "true" # Удаляет исходный архив при успехе
```

### 5. `copy` и `move` - Передача файлов
Копирует или перемещает файлы с помощью оптимизированного пула горутин `ants`.

```yaml
- action: copy # или "move"
  args:
    dest: "${TARGET_DIR}/backup"
    conflict: "overwrite"
    create_dirs: "true"
```

### 6. `rename` и `ext` - Манипуляция строками
Массовое изменение имен и расширений.

```yaml
- action: rename
  args:
    prefix: "processed_"
    suffix: "_v1"
    search: "old_string"
    replace: "new_string"

- action: ext
  args:
    to: ".bak"
```

### 7. `delete` - Удаление
Удаляет файлы, находящиеся в текущем контексте `FlowContext`.

```yaml
- action: delete
```

### 8. `cmd` - Выполнение Shell
Выполняет shell-команды над файлами. Используйте `{}` как плейсхолдер пути.

```yaml
- action: cmd
  args:
    exec: "chmod +x {}"
```

### 9. `var` - Динамические переменные
Устанавливает переменные прямо по ходу конвейера.

```yaml
- action: var
  args:
    NEW_PREFIX: "final_"
```

---

## 🧬 Пример полноценного DAG ETL

```yaml
env:
  INGEST_URL: "https://backend.internal/api/ingest"

nodes:
  - id: fetch_raw_data
    steps:
      - action: download
        args:
          url: "https://external.dev/dumps/db_dump.tar.zst"
          dest: "./raw"
          retries: "3"

  - id: extract_and_transform
    depends_on: ["fetch_raw_data"]
    steps:
      - action: extract
        args:
          dest: "./extracted"
          delete_source: "true"
      - action: rename
        args:
          prefix: "node_processed_"

  - id: compress_payload
    depends_on: ["extract_and_transform"]
    steps:
      - action: compress
        args:
          format: "zst"
          level: "best"
          output: "./out/payload.zst"

  - id: push_to_remote
    depends_on: ["compress_payload"]
    run_condition: "success"
    steps:
      - action: upload
        args:
          url: "${INGEST_URL}"
          method: "POST"
          retries: "5"
```
