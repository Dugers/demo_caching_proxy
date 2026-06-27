# Review для уровня Junior — Caching Reverse Proxy (ревизия v2)

> Фокус: корректность, базовые вещи, читаемость, первые тесты. «Оно работает и
> написано чисто, без выстрелов себе в ногу?» Заменяет прошлую версию.

## Коротко

Чисто и читаемо: мелкие функции, понятные имена, `golangci-lint` — 0 issues,
`go build`/`go vet` чистые, все имеющиеся тесты проходят. С прошлого ревью
закрыты заметные баги (recovery подключается, нет nil-паники, появились коды
ошибок origin и `X-Cache: BYPASS`). Но есть несколько ошибок, которые проявятся
сразу при запуске, и их легко поймать первыми же тестами.

## Что хорошо ✅
- Аккуратные table-driven тесты в `memory`, `cli`, `client` — это правильный
  стиль, продолжай так.
- `client_test.go` (timeout / bad request / positive) — хороший новый набор.
- Именование и размер функций; разбивка `server` на маленькие файлы.
- `errors.Is` + сентинелы (`client/errors.go`) — корректная работа с ошибками.

## Что починить (по важности)

### 🔴 1. Команда очистки кэша подключена не туда
`internal/server/run.go:26`:
```go
mux.HandleFunc("DELETE /__clear", s.ClearHandler)
```
ТЗ (§4) и твой же README говорят `DELETE /__cache`. Сейчас запрос на `/__cache`
не находит маршрут, попадает в обработчик `"/"` и **проксируется на origin** —
кэш не чистится. Исправь путь на `/__cache`.

### 🔴 2. В `ClearHandler` забыт `return`
`internal/server/handlers.go:27`:
```go
func (s *Server) ClearHandler(w http.ResponseWriter, r *http.Request) {
    if err := s.cacheService.Clear(); err != nil {
        s.writeInternal(w)   // записали статус 500...
    }
    w.WriteHeader(http.StatusOK) // ...и тут же пишем 200 → двойной WriteHeader
    _ = json.NewEncoder(w).Encode(map[string]string{"status": "cleared"})
}
```
После `writeInternal` нужен `return`. Иначе при ошибке отдаём 500, а следом 200 и
тело `cleared` (Go ругнётся «superfluous WriteHeader»).

### 🔴 3. Recovery отдаёт текст, а не JSON
`internal/server/middlewares.go:34`:
```go
http.Error(w, "Internal Server Error", http.StatusInternalServerError)
```
ТЗ (§20) требует тело `{"error":"internal_server_error"}`. У тебя уже есть
`s.writeInternal` — используй его (только поправь строку, см. ниже).

### 🟡 4. Строка ошибки не совпадает с ТЗ
`internal/server/responder.go:41` — `"internal_error"`, а ТЗ хочет
`"internal_server_error"`. Мелочь, но проверяющий сверяет дословно.

### 🟠 5. Логи показывают не тот адрес
`internal/server/middlewares.go:21`:
```go
"remote_address", origin+r.URL.RequestURI(),
```
Это URL origin, а не адрес клиента. Нужен `r.RemoteAddr`. И ещё: ТЗ (§20) просит
логировать **status code ответа** — для этого заведи маленькую обёртку над
`http.ResponseWriter`, которая запоминает код:
```go
type statusRecorder struct {
    http.ResponseWriter
    status int
}
func (r *statusRecorder) WriteHeader(c int) { r.status = c; r.ResponseWriter.WriteHeader(c) }
```
и логируй `rec.status`.

### 🔴 6. Dockerfile не соберётся
`Dockerfile:15` копирует `/app/cachin-proxy`, а бинарь называется
`caching-proxy`. Опечатка с прошлого ревью. Поправь имя — иначе образ собирается,
но контейнер не стартует.

## Первые тесты, которые стоит написать

Главный пробел — пакет `server` не покрыт вообще. Ты написал в чате, что там
«вызов уже готового, что уже протестировано» — но как раз эти 4 бага выше живут
именно в `server`, и ни один существующий тест их не видит. Это и есть та логика,
которую проверяют через `httptest`. Минимальный набор (фейковый origin —
`httptest.NewServer`):

```go
func TestGetMissThenHit(t *testing.T) {
    var hits int
    origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        hits++
        w.WriteHeader(200); _, _ = w.Write([]byte("ok"))
    }))
    defer origin.Close()
    // собрать Server с реальным cache.Service + client, origin.URL как origin
    // 1-й GET /products/1 → X-Cache: MISS, hits == 1
    // 2-й GET /products/1 → X-Cache: HIT,  hits всё ещё 1
}
```
Дальше по аналогии: разные query → разные записи; POST → `BYPASS` и не кэшируется;
`DELETE /__cache` чистит (этот тест сразу подсветит баг №1); `GET /__health`;
origin недоступен → 502; паника → 500 JSON (подсветит баг №3).

## Growth vector

**Привычка «запусти как чужой человек».** Перед сдачей пройди по своему README
руками: собери Docker, дёрни каждый описанный эндпоинт. Все 6 проблем выше
(clear-путь, recovery, Docker) — это вещи, которые не видны при чтении кода, но
мгновенно видны при запуске. Один прогон по README + первый `httptest` поймали бы
их все.
</content>
