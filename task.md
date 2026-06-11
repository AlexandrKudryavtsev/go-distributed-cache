# Техническое задание

## Проект

Разработать in-memory distributed cache на Go.

Система должна хранить данные в памяти, поддерживать TTL, eviction policy и распределение ключей между несколькими cache-ноды.

---

## Цель проекта

Научиться проектировать cache-систему с:

* key-value storage;
* TTL;
* expiration;
* LRU eviction;
* consistent hashing;
* node routing;
* replication;
* health checks;
* graceful shutdown;
* concurrency-safe storage.

---

## Основной сценарий

Клиент отправляет запрос:

`PUT /cache/user:1`

Cache сохраняет значение по ключу.

Клиент читает значение:

`GET /cache/user:1`

Если ключ существует и не истёк, cache возвращает значение.

Если ключа нет или он истёк, cache возвращает:

`404 Not Found`

---

## Требования

### 1. HTTP API

Каждая cache-нода должна запускать HTTP-сервер.

Минимальные endpoints:

* `PUT /cache/{key}` — сохранить значение;
* `GET /cache/{key}` — получить значение;
* `DELETE /cache/{key}` — удалить значение;
* `GET /stats` — статистика ноды;
* `GET /health` — health check.

---

### 2. Cache item model

Каждый item должен содержать:

* key;
* value;
* created_at;
* expires_at;
* last_accessed_at;
* access_count;
* size_bytes.

Если TTL не указан, ключ хранится без expiration.

---

### 3. Set

`PUT /cache/{key}`

Body:

```json
{
  "value": "some-data",
  "ttl_seconds": 60
}
```

Требования:

* сохранить значение по ключу;
* если ключ уже есть — перезаписать;
* если `ttl_seconds > 0`, выставить `expires_at`;
* если размер cache превышает лимит — выполнить eviction.

---

### 4. Get

`GET /cache/{key}`

Если ключ существует и не истёк:

* вернуть значение;
* обновить `last_accessed_at`;
* увеличить `access_count`.

Если ключ отсутствует или истёк:

* вернуть HTTP 404.

---

### 5. Delete

`DELETE /cache/{key}`

Если ключ существует — удалить.

Если ключа нет — вернуть HTTP 404.

---

### 6. TTL и Expiration

Cache должна поддерживать автоматическое удаление истёкших ключей.

Фоновый cleaner должен периодически проходить по cache и удалять expired items.

Пример конфига:

```yaml
cache:
  cleanup_interval: "10s"
```

---

### 7. LRU Eviction

Если cache превысила лимит памяти или лимит количества ключей, необходимо удалить least recently used элементы.

LRU означает:

> удалить ключи, которые дольше всего не читались.

Минимальные лимиты:

```yaml
cache:
  max_keys: 10000
  max_size_bytes: 104857600
```

---

### 8. Distributed Mode

Система должна поддерживать несколько cache-нод.

Пример:

```yaml
cluster:
  self: "node-1"
  nodes:
    - name: "node-1"
      url: "http://localhost:9001"
    - name: "node-2"
      url: "http://localhost:9002"
    - name: "node-3"
      url: "http://localhost:9003"
```

Каждая нода должна знать список всех нод.

---

### 9. Consistent Hashing

Для каждого ключа нужно определять owner-ноду через consistent hashing.

Пример:

```text
user:1 -> node-2
session:abc -> node-1
product:55 -> node-3
```

Если текущая нода не является owner для ключа, она должна перенаправить запрос owner-ноду.

Минимальный вариант:

* HTTP redirect/proxy request на owner-ноду;
* либо вернуть `307 Temporary Redirect`.

---

### 10. Replication

Каждый ключ должен сохраняться не только на owner-ноду, но и на N replica-ноды.

Пример:

```yaml
cluster:
  replication_factor: 2
```

Если owner-нода недоступна, read может быть выполнен с replica-ноды.

Минимальный вариант:

* write идёт на owner + replicas;
* read сначала идёт на owner;
* если owner недоступен — попробовать replica.

---

### 11. Health Checks

Каждая нода должна периодически проверять доступность других нод:

`GET /health`

Если нода недоступна, она должна временно исключаться из routing.

После восстановления нода должна вернуться в cluster.

---

### 12. Stats

`GET /stats`

Возвращает:

```json
{
  "node": "node-1",
  "keys": 123,
  "size_bytes": 1048576,
  "hits": 1000,
  "misses": 250,
  "evictions": 10,
  "expired": 44,
  "replication_errors": 3
}
```

---

### 13. Конфигурация

Конфигурация должна загружаться из YAML.

Пример:

```yaml
server:
  port: 9001
  read_timeout: "5s"
  write_timeout: "10s"
  shutdown_timeout: "5s"

cache:
  max_keys: 10000
  max_size_bytes: 104857600
  cleanup_interval: "10s"

cluster:
  self: "node-1"
  replication_factor: 2
  health_check_interval: "5s"
  nodes:
    - name: "node-1"
      url: "http://localhost:9001"
    - name: "node-2"
      url: "http://localhost:9002"
    - name: "node-3"
      url: "http://localhost:9003"

logger:
  format: "text"
  level: "debug"
  add_source: false
```

---

### 14. Logging

Использовать `log/slog`.

Логировать:

* старт ноды;
* остановку ноды;
* добавление ключа;
* удаление ключа;
* eviction;
* expiration;
* forwarding request на другую ноду;
* изменение health-состояния ноды;
* ошибки replication.

Не логировать каждый успешный `GET`, если уровень не `debug`.

---

### 15. Graceful Shutdown

При SIGINT/SIGTERM нода должна:

* перестать принимать новые HTTP-запросы;
* завершить текущие запросы;
* остановить background cleaner;
* остановить health checker;
* корректно завершить приложение.

---

## Нефункциональные требования

### Потокобезопасность

Cache должна корректно работать при параллельных клиентах.

Не допускаются:

* data race;
* потеря данных из-за конкурентных `PUT`;
* неконсистентная статистика;
* повреждение LRU-структуры;
* одновременное удаление и чтение одного item без синхронизации.

Проверка:

```bash
go test -race ./...
```

---

### Производительность

Операции `GET`, `PUT`, `DELETE` должны работать в среднем за O(1) на одной ноде.

LRU eviction тоже должен быть O(1) или близко к O(1).

---

### Ограничения первой версии

В первой версии не нужно делать:

* persistence на диск;
* Redis protocol;
* Raft;
* automatic cluster discovery;
* distributed transactions;
* strong consistency.

---

## Критерии приемки

Проект считается завершенным, если:

1. Можно сохранить значение через `PUT /cache/{key}`.
2. Можно получить значение через `GET /cache/{key}`.
3. Можно удалить значение через `DELETE /cache/{key}`.
4. TTL удаляет истёкшие ключи.
5. LRU удаляет старые элементы при превышении лимита.
6. Несколько нод распределяют ключи через consistent hashing.
7. Запрос на не-owner ноду перенаправляется owner-ноду.
8. Значения реплицируются на replica-ноды.
9. При падении owner-ноды read может выполниться с replica.
10. Health checker исключает недоступные ноды.
11. `/stats` возвращает корректную статистику.
12. Graceful shutdown работает.
13. `go test -race ./...` проходит без data race.

---

## Рекомендуемые этапы реализации

### Этап 1

Config, logger, HTTP server, graceful shutdown.

### Этап 2

In-memory key-value storage: `PUT`, `GET`, `DELETE`.

### Этап 3

TTL и background cleaner.

### Этап 4

Stats: hits, misses, keys, size_bytes.

### Этап 5

LRU eviction на одной ноде.

### Этап 6

Cluster config и список нод.

### Этап 7

Consistent hashing.

### Этап 8

Forwarding request на owner-ноду.

### Этап 9

Replication factor.

### Этап 10

Health checker между нодами.

### Этап 11

Тесты, README, примеры запуска нескольких нод.
