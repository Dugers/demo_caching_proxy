# Caching Reverse Proxy

Небольшой reverse-proxy на Go: принимает HTTP-запросы, проксирует их на указанный
origin и кэширует ответы в памяти с TTL. На повторный одинаковый запрос ответ
отдаётся из кэша, без обращения к origin.

## Возможности

- Проксирование `GET, HEAD, POST, PUT, PATCH, DELETE`.
- In-memory кэш с TTL (кэшируются только `GET` и `HEAD`).
- Заголовок `X-Cache: HIT | MISS | BYPASS`.
- Служебные endpoint'ы: `GET /__health`, `DELETE /__cache`.
- Таймаут запросов в origin, ответы `502` / `504` при сбоях origin.
- Graceful shutdown по `SIGINT` / `SIGTERM`.

## Запуск локально

```bash
go build -o bin/caching-proxy ./cmd/caching-proxy
./bin/caching-proxy serve --port 3000 --origin https://dummyjson.com
```

Флаги команды `serve`:

| Флаг | Обязательный | По умолчанию | Описание |
|---|---|---|---|
| `--port` | да | — | порт, на котором слушает proxy |
| `--origin` | да | — | базовый URL origin-сервера |
| `--ttl` | нет | `60s` | время жизни записи кэша (`30s`, `5m`, …) |
| `--timeout` | нет | `10s` | таймаут запроса в origin |

Через Taskfile:

```bash
task run -- serve --port 3000 --origin https://dummyjson.com
task test     # тесты
task lint     # линтер
task check    # lint + test
```

## Запуск через Docker

```bash
docker build -t caching-proxy .
docker run --rm -p 3000:3000 caching-proxy serve --port 3000 --origin https://dummyjson.com
```

## Примеры запросов

```bash
# Первый запрос идёт в origin → X-Cache: MISS
curl -i http://localhost:3000/products/1

# Повторный такой же запрос отдаётся из кэша → X-Cache: HIT
curl -i http://localhost:3000/products/1

# Разные query — разные записи кэша (оба MISS)
curl -i "http://localhost:3000/products/1?lang=ru"
curl -i "http://localhost:3000/products/1?lang=en"

# POST не кэшируется → X-Cache: BYPASS
curl -i -X POST http://localhost:3000/products/add
```

Проверить HIT/MISS можно по заголовку `X-Cache` в ответе (`curl -i`).

## Служебные endpoint'ы

```bash
# Проверка живости
curl http://localhost:3000/__health
# {"status":"ok"}

# Полная очистка кэша
curl -X DELETE http://localhost:3000/__cache
# {"status":"cleared"}
```

## Ключ кэша

Ключ строится из HTTP-метода, пути и query string. Заголовки в ключ не входят.
Перед отправкой в origin proxy принудительно ставит `Accept-Encoding: identity`,
а из ответа удаляет hop-by-hop заголовки (`Connection`, `Keep-Alive`,
`Transfer-Encoding` и др.).

## Ограничения

- Кэш хранится только в памяти процесса: рестарт очищает его, в нескольких
  репликах кэш не разделяется.
- Нет ограничения размера кэшируемого тела и вытеснения по объёму — записи живут
  до истечения TTL.
- Кэшируются любые ответы кэшируемых методов (статус ответа в расчёт не берётся).
</content>
