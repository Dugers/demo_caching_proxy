# Caching Reverse Proxy

## 1. Цель проекта

Необходимо реализовать CLI-приложение на Go, которое запускает HTTP reverse proxy сервер.

Сервер принимает входящие HTTP-запросы, перенаправляет их на указанный origin-сервер, получает ответ, кэширует его и при повторном таком же запросе возвращает ответ из кэша без обращения к origin.

Проект должен закрепить:

* базовый Go backend;
* `net/http`;
* работу с `context`;
* graceful shutdown;
* middleware;
* in-memory cache;
* `sync.Mutex` / `sync.RWMutex`;
* тестирование HTTP-сервера;
* CLI;
* Docker;
* linting;
* CI.

---

## 2. Технологии

Обязательно использовать:

* Go;
* стандартную библиотеку `net/http`;
* `context`;
* `sync.RWMutex`;
* `cobra` для CLI;
* `golangci-lint`;
* `Taskfile`;
* Docker;
* GitHub Actions;
* `httptest` для тестов.

Разрешено использовать:

* `log/slog` для логирования;
* `net/http/httputil` только если сам понимаешь, как работает проксирование.

Запрещено использовать:

* Gin;
* Echo;
* Chi;
* Fiber;
* Redis;
* PostgreSQL;
* сторонние cache-библиотеки;
* сторонние reverse proxy библиотеки.

---

## 3. CLI

Приложение должно называться:

```bash
caching-proxy
```

### Команда запуска

```bash
caching-proxy serve --port 3000 --origin http://dummyjson.com
```

Параметры:

* `--port` — порт, на котором запускается proxy;
* `--origin` — базовый URL сервера, куда нужно проксировать запросы.

Оба параметра обязательны.

Если `--port` не передан — вернуть ошибку.

Если `--origin` не передан — вернуть ошибку.

Если `--origin` не является валидным URL — вернуть ошибку.

Если порт занят — приложение должно завершиться с понятной ошибкой.

---

## 4. Команда очистки кэша

Так как кэш находится в памяти процесса, отдельная команда `clear-cache` не должна чистить кэш уже запущенного сервера.

В рамках этого проекта нужно реализовать HTTP endpoint для очистки кэша.

```http
DELETE /__cache
```

Ответ:

```json
{
  "status": "cleared"
}
```

После вызова `DELETE /__cache` все сохраненные ответы должны быть удалены.

---

## 5. Healthcheck

Добавить endpoint:

```http
GET /__health
```

Ответ:

```json
{
  "status": "ok"
}
```

Этот endpoint не должен проксироваться на origin и не должен попадать в кэш.

---

## 6. Основное поведение proxy

Если сервер запущен так:

```bash
caching-proxy serve --port 3000 --origin http://dummyjson.com
```

и пользователь делает запрос:

```http
GET http://localhost:3000/products/1
```

proxy должен отправить запрос на:

```http
GET http://dummyjson.com/products/1
```

и вернуть клиенту ответ origin-сервера.

---

## 7. Поддерживаемые HTTP методы

Proxy должен поддерживать:

* `GET`;
* `HEAD`;
* `POST`;
* `PUT`;
* `PATCH`;
* `DELETE`.

Кэшировать нужно только:

* `GET`;
* `HEAD`.

Остальные методы должны только проксироваться и не должны сохраняться в кэш.

---

## 8. Ключ кэша

Ключ кэша должен учитывать:

* HTTP method;
* path;
* query string.

Пример:

```text
GET /products/1
GET /products/1?lang=ru
GET /products/1?lang=en
```

Это три разных ключа.

Headers в ключ кэша включать не нужно, кроме случая с `Accept-Encoding`.

Чтобы избежать проблем с gzip/br, proxy должен принудительно отправлять в origin:

```http
Accept-Encoding: identity
```

---

## 9. Что именно кэшировать

Для каждого кэшированного ответа нужно сохранить:

* status code;
* response headers;
* response body;
* время сохранения.

Структура может быть примерно такой:

```go
type CacheEntry struct {
    StatusCode int
    Headers    http.Header
    Body       []byte
    CreatedAt  time.Time
}
```

Кэш должен быть потокобезопасным.

Обязательно использовать `sync.RWMutex`.

На чтение кэша использовать `RLock`.

На запись/очистку кэша использовать `Lock`.

---

## 10. TTL кэша

Добавить параметр CLI:

```bash
--ttl 60s
```

По умолчанию:

```text
60s
```

Примеры:

```bash
caching-proxy serve --port 3000 --origin http://dummyjson.com --ttl 30s
caching-proxy serve --port 3000 --origin http://dummyjson.com --ttl 5m
```

Если запись кэша старше TTL, ее нужно считать протухшей:

* удалить из кэша;
* заново сходить в origin;
* сохранить новый ответ.

---

## 11. Заголовки cache status

Каждый ответ proxy должен содержать один из заголовков:

```http
X-Cache: HIT
```

или

```http
X-Cache: MISS
```

Если ответ вернулся из кэша:

```http
X-Cache: HIT
```

Если proxy сходил в origin:

```http
X-Cache: MISS
```

Для `POST`, `PUT`, `PATCH`, `DELETE` всегда:

```http
X-Cache: BYPASS
```

Для служебных endpoints `/__health` и `/__cache` заголовок `X-Cache` не обязателен.

---

## 12. Работа с headers

Proxy должен копировать headers из ответа origin в ответ клиенту.

Но нужно удалить hop-by-hop headers:

* `Connection`;
* `Keep-Alive`;
* `Proxy-Authenticate`;
* `Proxy-Authorization`;
* `TE`;
* `Trailer`;
* `Transfer-Encoding`;
* `Upgrade`.

Эти headers нельзя прокидывать напрямую.

---

## 13. Работа с request body

Для методов `POST`, `PUT`, `PATCH`, `DELETE` proxy должен передавать body запроса в origin.

Для `GET` и `HEAD` body можно не поддерживать.

---

## 14. Ошибки origin

Если origin недоступен, proxy должен вернуть:

```http
502 Bad Gateway
```

Тело ответа:

```json
{
  "error": "bad_gateway"
}
```

Если запрос в origin превысил timeout, proxy должен вернуть:

```http
504 Gateway Timeout
```

Тело ответа:

```json
{
  "error": "gateway_timeout"
}
```

---

## 15. Timeout

Добавить параметр CLI:

```bash
--timeout 10s
```

По умолчанию:

```text
10s
```

Этот timeout должен применяться к запросам в origin.

Использовать `context.WithTimeout`.

---

## 16. Graceful shutdown

Сервер должен корректно завершаться при получении сигналов:

* `SIGINT`;
* `SIGTERM`.

При завершении:

* перестать принимать новые запросы;
* дождаться завершения текущих запросов;
* завершиться без panic.

Timeout graceful shutdown:

```text
5s
```

---

## 17. Архитектура проекта

Рекомендуемая структура:

```text
.
├── cmd
│   └── caching-proxy
│       └── main.go
├── internal
│   ├── app
│   │   └── app.go
│   ├── cli
│   │   └── root.go
│   ├── config
│   │   └── config.go
│   ├── proxy
│   │   ├── server.go
│   │   ├── handler.go
│   │   ├── logging.go
│   │   ├── recovery.go
│   │   └── headers.go
│   └── cache
│       ├── cache.go
│       └── memory.go
├── Taskfile.yml
├── Dockerfile
├── .golangci.yml
├── .github
│   └── workflows
│       └── ci.yml
└── README.md
```

Слои:

* `cli` — парсинг аргументов;
* `config` — конфигурация приложения;
* `app` — сборка зависимостей;
* `proxy` — HTTP сервер и proxy logic;
* `cache` — интерфейс и in-memory реализация.

---

## 18. Интерфейс кэша

Кэш должен быть спрятан за интерфейсом.

Пример:

```go
type Cache interface {
    Get(key string) (CacheEntry, bool)
    Set(key string, entry CacheEntry)
    Delete(key string)
    Clear()
}
```

Это нужно, чтобы в будущем можно было заменить memory cache на Redis.

---

## 19. Логирование

Использовать `log/slog`.

Логировать:

* старт сервера;
* origin;
* port;
* cache hit;
* cache miss;
* cache clear;
* ошибки origin;
* graceful shutdown.

Не логировать полностью response body.

---

## 20. Middleware

В проекте нужно реализовать только два middleware:

### 1. Logging middleware

Middleware должен логировать каждый HTTP-запрос.

Логировать:

- HTTP method;
- path;
- query string;
- response status code;
- duration;
- remote address;
- user agent.

Для получения status code нужно использовать wrapper над `http.ResponseWriter`.

Кэширование не должно быть реализовано как middleware. Cache logic должна находиться внутри proxy handler.

### 2. Recovery middleware

Middleware должен перехватывать panic внутри HTTP handler'ов.

При panic:

- записать ошибку в лог;
- вернуть клиенту `500 Internal Server Error`;
- тело ответа должно быть JSON:

```json
{
  "error": "internal_server_error"
}
```

## 21. Тесты

Обязательно покрыть тестами:

### Unit tests

* генерация cache key;
* удаление hop-by-hop headers;
* TTL expiration;
* memory cache `Get/Set/Clear`.

### HTTP tests через `httptest`

* `GET` первый раз возвращает `X-Cache: MISS`;
* повторный `GET` возвращает `X-Cache: HIT`;
* разные query string дают разные cache entries;
* `POST` не кэшируется и возвращает `X-Cache: BYPASS`;
* `DELETE /__cache` очищает кэш;
* `GET /__health` возвращает `{ "status": "ok" }`;
* origin error возвращает `502`.

---

## 22. Линтинг

Добавить `.golangci.yml`.

Обязательно включить:

* `errcheck`;
* `govet`;
* `staticcheck`;
* `unused`;
* `ineffassign`;
* `revive`;
* `gofumpt`;
* `goimports`.

Команда:

```bash
task lint
```

---

## 23. Taskfile

Добавить команды:

```bash
task run
task build
task test
task lint
task check
task docker-build
```

`task check` должен запускать:

```bash
task lint
task test
```

---

## 24. Docker

Добавить multi-stage `Dockerfile`.

Приложение должно запускаться так:

```bash
docker build -t caching-proxy .
docker run --rm -p 3000:3000 caching-proxy serve --port 3000 --origin http://dummyjson.com
```

---

## 25. GitHub Actions

Добавить workflow:

```text
.github/workflows/ci.yml
```

CI должен запускать:

* lint;
* tests;
* build.

---

## 26. README

В README описать:

* что делает проект;
* как запустить локально;
* как запустить через Docker;
* примеры запросов;
* как проверить HIT/MISS;
* как очистить кэш;
* какие ограничения есть у проекта.

---

## 27. Критерии готовности

Проект считается выполненным, если:

* CLI запускает proxy сервер;
* `GET` запросы кэшируются;
* `POST/PUT/PATCH/DELETE` не кэшируются;
* `X-Cache` корректно показывает `HIT`, `MISS`, `BYPASS`;
* TTL работает;
* очистка кэша работает;
* healthcheck работает;
* origin timeout обрабатывается;
* graceful shutdown реализован;
* есть unit и HTTP tests;
* есть Dockerfile;
* есть Taskfile;
* есть golangci-lint;
* есть GitHub Actions;
* README позволяет другому человеку запустить проект без объяснений.
