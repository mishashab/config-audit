# Config Audit

Утилита на Go для анализа YAML- и JSON-конфигураций веб-приложений и поиска потенциально опасных настроек. Приложение поддерживает консольный режим, HTTP REST API и gRPC API, что соответствует базовому заданию и дополнительным расширениям из постановки задачи.

## Задача

Реализована утилита, которая:

- принимает путь к конфигурационному файлу первым позиционным аргументом;
- поддерживает чтение конфигурации из stdin;
- парсит YAML и JSON;
- проверяет конфигурацию по набору правил безопасности;
- выводит найденные проблемы с уровнями `LOW`, `MEDIUM`, `HIGH`;
- для каждой проблемы возвращает краткое объяснение и рекомендацию;
- завершает выполнение с ошибкой, если найдена хотя бы одна проблема, кроме режима `--silent`.

Архитектура сделана расширяемой: можно добавлять новые парсеры форматов, новые правила и новые рекомендации без изменения общего контура приложения.

## Дополнительные задания
### Сделано
В проекте реализованы следующие дополнительные возможности:

- запуск утилиты как HTTP-сервера с REST API и gRPC-сервера одновременно;
- передача конфигурации на проверку файлом или строкой;
- возврат массива проблем в ответе.

### Не сделано (не унифицируется с микросервисом, тут надо отдельные проекты делать(консоль и сервис), чтобы было архитектурно красиво)
- рекурсивный анализ директории с конфигами;
- проверка прав доступа через `os.Stat`.
-
## Архитектурные особенности

Проект реализован с заделом на расширяемость:

- парсеры форматов регистрируются отдельно;
- набор правил проверок регистрируется отдельно;
- HTTP и gRPC используют общий сервис аудита;
- добавление нового правила не требует изменения транспортного слоя;
- добавление нового формата можно реализовать через новый parser.


## Поддерживаемые режимы

### Консольное приложение

Точка входа:

```bash

cmd\console\main.go
```

Консольный режим поддерживает:

- проверку файла по пути;
- проверку конфигурации из stdin;
- возврат кода ошибки при наличии проблем;
- флаг `-s`, `--silent` для отключения ошибочного exit code.

### Сервис

Точка входа:

```bash

cmd\api\main.go
```

Сервисный режим поднимает одновременно:

- HTTP REST API;
- gRPC API;
- Swagger UI для ручной проверки HTTP методов.

## Рабочая директория

Рабочая директория приложения:

```text
APP
```

Все команды в примерах ниже предполагают запуск из директории `APP`.

## Конфигурация сервиса

```bash
 
nano config/config.yaml
```

## Поддерживаемые форматы

- YAML
- JSON

## Правила проверки

Реализованы следующие базовые правила:

- логирование в debug-режиме;
- среда выполнения (env) в debug-режиме;
- пароль в открытом виде;
- использование `0.0.0.0` без ограничений;
- отключенный TLS;
- использование устаревших или небезопасных алгоритмов.

Примеры того, что считается проблемой:

- `debug` / `mode: debug` / `log.level: debug`;
- `password`, `secret`, `token` в открытом виде;
- `host` или `interface` со значением `0.0.0.0`;
- `insecure_skip_verify: true`;
- `TLS1.0`, `TLS1.1`, `MD5`, `SHA1`, `RC4` и другие слабые значения.

## Уровни проблем

Каждая найденная проблема содержит:

- `severity`: `LOW`, `MEDIUM`, `HIGH`;
- `message`: краткое описание проблемы;
- `advice`: рекомендацию по исправлению.

Примеры:

```text
HARD: Password stored in plain text at api.auth.password. Use environment variables or secret storage for api.auth.password
HARD: Password stored in plain text at api.auth.token. Use environment variables or secret storage for api.auth.token
HARD: Use of deprecated encryption algorithm 'SHA1' at crypto.hash. Replace with modern secure algorithm (AES-256, ChaCha20, etc.)
HARD: Use of deprecated encryption algorithm 'DES' at crypto.cipher. Replace with modern secure algorithm (AES-256, ChaCha20, etc.)
HARD: unrestricted bind to 0.0.0.0 or :: at api.host. specify concrete IP address or restrict network access
```

## Примеры входных конфигураций

Расположены в каталоге test


## Запуск консольного приложения

### Проверка файла

```bash

go run ./cmd/console/main.go ../test/test_1.json
```

### Проверка файла в silent-режиме

```bash

go run ./cmd/console/main.go --silent ../test/test_1.json
```

или:

```bash
go run ./cmd/console/main.go -s ../test/test_1.json
```

### Проверка через stdin

```bash
cat ../test/test_1.json | go run ./cmd/console/main.go --stdin
```

### Проверка строки напрямую

```bash
echo '{"log":{"level":"debug"}}' | go run ./cmd/console/main.go --stdin
```

## Коды завершения

Консольное приложение работает так:

- `0` — проблем нет;
- `1` — произошла ошибка обработки или найдены проблемы, если не включён `--silent`.

## Тестовые файлы

Для локальной проверки можно использовать файл:

```text
../test/test_1.json
```

## Запуск сервиса

```bash
go run ./cmd/api/main.go
```

После запуска доступны:

- HTTP API на `http://localhost:10010`;
- gRPC API на `localhost:10011`;
- Swagger UI на `http://localhost:10010/swagger/index.html`.

## HTTP API

Базовый префикс:

```text
/api/v1
```

### Проверка конфигурации из текста

```text
POST /api/v1/check-config
```

Тело запроса: raw text (`text/plain`).

Пример:

```bash
curl -X POST 'http://localhost:10010/api/v1/check-config' \
  -H 'Content-Type: text/plain' \
  --data-binary $'app:\n  mode: "debug"\n  version: "1.0.0"\nnetwork:\n  interface: "0.0.0.0"\n  port: 9000\nauth:\n  credentials:\n    username: "admin"\n    password: "qwerty123"\nsecurity:\n  tls:\n    insecure_skip_verify: true\n    min_version: "TLS1.0"\nfiles:\n  upload_dir: "/tmp/uploads"\n  permissions: "world_readable"\ncrypto:\n  legacy_algorithm: "RC4"\n  key_length: 128'
```

### Проверка конфигурации из файла

```text
POST /api/v1/check-file-config
```

Тело запроса: `multipart/form-data`.

Пример:

```bash
curl -X POST 'http://localhost:10010/api/v1/check-file-config' \
  -F 'file=@../test/test_1.json'
```

### Ответ HTTP API

Пример структуры ответа:

```json
{
  "issues": [
    {
      "severity": "HIGH",
      "message": "plaintext password detected",
      "advice": "Move the password to a secret store or environment variable."
    }
  ],
  "ok": false
}
```

## Swagger

Swagger UI доступен по адресу:

```text
http://localhost:10010/swagger/index.html
```

Через Swagger удобно тестировать HTTP API вручную.

## gRPC API

Сервис:

```text
configcheck.ConfigCheckService
```

Методы:

- `CheckConfig` — проверка конфигурации, переданной текстом;
- `CheckFileConfig` — проверка файла, переданного потоково чанками.

### Proto

```proto
syntax = "proto3";

package configcheck;

option go_package = "internal/pb";

service ConfigCheckService {
  rpc CheckConfig(CheckConfigRequest)
      returns (CheckConfigResponse);
  rpc CheckFileConfig(stream CheckFileConfigRequest)
      returns (CheckConfigResponse);
}

message CheckConfigRequest {
  string config = 1;
}

message CheckFileConfigRequest {
  bytes chunk = 1;
}

message Issue {
  string severity = 1;
  string message = 2;
  string advice = 3;
}

message CheckConfigResponse {
  repeated Issue issues = 1;
  bool ok = 2;
}
```

### Проверка `CheckConfig` через grpcurl

```bash
grpcurl \
  -plaintext \
  -emit-defaults \
  -proto '///wsl.localhost/Ubuntu/home/config-audit/app/proto/config_check.proto' \
  -import-path '///wsl.localhost/Ubuntu/home/config-audit/app/proto' \
  -d '{"config":"app:\n  mode: \"debug\"\n  version: \"1.0.0\"\nnetwork:\n  interface: \"0.0.0.0\"\n  port: 9000\nauth:\n  credentials:\n    username: \"admin\"\n    password: \"qwerty123\"\nsecurity:\n  tls:\n    insecure_skip_verify: true\n    min_version: \"TLS1.0\"\nfiles:\n  upload_dir: \"/tmp/uploads\"\n  permissions: \"world_readable\"\ncrypto:\n  legacy_algorithm: \"RC4\"\n  key_length: 128"}' \
  'localhost:10011' \
  configcheck.ConfigCheckService.CheckConfig
```

### Проверка `CheckFileConfig`

Для проверки gRPC-метода с файлом используйте тестовый клиент:

```bash
go run ./test_grpc/main.go
```

## HTTP Controller

Маршруты HTTP API:

- `POST /api/v1/check-config` — проверка конфигурации из текста;
- `POST /api/v1/check-file-config` — проверка конфигурации из файла.
