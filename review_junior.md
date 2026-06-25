# Review для уровня Junior — Caching Reverse Proxy

> Фокус: корректность, базовые вещи, читаемость, первые тесты. «Оно работает и написано чисто, без выстрелов себе в ногу?»
> Общая картина и метрики — в `review.md`.

## 1. Что ты уже делаешь правильно

- ✅ **Структура пакетов читается.** Любой новичок угадает, где лежит CLI, где кэш, где HTTP. Это сильнее, чем кажется.
- ✅ **Валидация входа в CLI** (`internal/cli/root.go:37-48`) — порт, схема URL, host, диапазон ttl. И ты её **протестировал** (92% покрытия). Это правильный рефлекс.
- ✅ **Table-driven тесты** в `cli` и `memory` — это идиоматичный Go-стиль, и ты пишешь их уверенно, с negative-кейсами (границы порта/ttl, ftp-схема).
- ✅ **`testutil.Ptr`** — хороший приём, чтобы таблицы с опциональными полями читались чисто.
- ✅ Конструкторы `New(...)` с зависимостями вместо глобалов — отличная привычка.

## 2. Баги и footguns

### 🔴 Recovery middleware не работает (баг в цикле)
`internal/server/run.go:16-21`:
```go
func Chain(h http.Handler, m ...Middleware) http.Handler {
	for i := len(m) - 1; i > 0; i-- {   // i > 0 — последний (нулевой) middleware пропущен!
		h = m[i](h)
	}
	return h
}
```
При вызове `Chain(mux, NewPanicMiddleware, NewLoggerMiddleware)` индекс `0` (recovery) **никогда не применяется**. Panic в хендлере не будет перехвачен твоим middleware.
```go
// после:
for i := len(m) - 1; i >= 0; i-- {   // >= 0
	h = m[i](h)
}
```

### 🔴 Возможная nil-паника в `DoRequest`
`internal/server/handler.go:18-34` — заголовки копируются *до* проверки ошибки:
```go
req, err := http.NewRequestWithContext(reqCtx, reqSnap.Method, reqSnap.URL, bytes.NewReader(reqSnap.Body))
for k, v := range reqSnap.Headers {   // если err != nil, req == nil → паника
	req.Header[k] = append([]string(nil), v...)
}
if err != nil { ... }
```
```go
// после: сначала проверяем ошибку
req, err := http.NewRequestWithContext(...)
if err != nil {
	return nil, err
}
for k, v := range reqSnap.Headers {
	req.Header[k] = append([]string(nil), v...)
}
```
Правило: **проверяй `err` сразу после вызова, до использования результата.** В Go это почти всегда первый `if` после функции.

### 🟠 Ошибка проглатывается и превращается в `nil, nil`
`handler.go:30-32`: при `ctx.Err() != nil` возвращается `(nil, nil)`. Вызывающий код не отличит «origin не ответил» от «контекст отменён». Возвращай ошибку, а не `nil`.

## 3. Базовые вещи и идиомы

- 🔴 **Имя файла конфига линтера.** `.golanchi.yml` → должно быть `.golangci.yml`. Сейчас `golangci-lint` пишет `No config file detected` и работает на дефолтах — все твои настройки игнорируются. Внутри тоже опечатки: `version '2'` (нет `:`), `ineffasing` → `ineffassign`, `revire` → `revive`.
- 🟠 **Не игнорируй возвраты ошибок** (errcheck): `resp.Body.Close()` (`handler.go:42`) и `r.Set(...)` в тесте (`repository_test.go:118`). Если осознанно игнорируешь — пиши явно `_ = resp.Body.Close()`.
- 🟡 `if ttl, _ := r.ttls[key]; ...` (`memory/get.go:14`) — лишний `, _`. Для map-доступа с одним значением: `if ttl := r.ttls[key]; ttl > ...`.
- 🟡 Опечатка `decs:` → `desc:` в `Taskfile.yml:20`.
- 🟡 Ключи лога с пробелами и заглавными: `"Remote address"`, `"User agent"` (`middlewares.go`). В slog принято `snake_case` без пробелов: `"remote_addr"`, `"user_agent"` — так логи парсятся.

## 4. README ↔ код

🔴 **README.md пустой (0 строк).** А спецификация (§26) и критерий готовности (§27) прямо требуют: «README позволяет другому человеку запустить проект без объяснений». Это самый дешёвый из крупных пробелов — 20 минут работы, а доверие к проекту вырастает сразу. Минимум:
```markdown
# Caching Proxy
## Запуск
task run -- serve --port 3000 --origin https://dummyjson.com
## Проверка кэша
curl -i localhost:3000/products/1   # X-Cache: MISS
curl -i localhost:3000/products/1   # X-Cache: HIT
## Очистка кэша
curl -X DELETE localhost:3000/__cache
## Ограничения
- кэш только в памяти, теряется при рестарте
```
(Заодно увидишь, что часть описанного — `serve`, `/__cache` — ещё не реализована: README как способ поймать расхождение с ТЗ.)

## 5. Твои первые тесты для `server`

Ты сам сказал, что поленился — вот готовый шаблон, который ты просто допишешь. Идея: поднять фейковый origin через `httptest.NewServer`, направить на него прокси, проверить заголовки.

```go
package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"caching_proxy/internal/cache"
	"caching_proxy/internal/cache/repository/memory"
	"caching_proxy/internal/server"
	"log/slog"
	"io"
)

func newProxy(t *testing.T, originURL string) http.Handler {
	t.Helper()
	repo := memory.New(60)
	svc := cache.New(repo)
	s := server.New(svc, http.DefaultClient, slog.New(slog.NewTextHandler(io.Discard, nil)))
	return http.HandlerFunc(s.NewHandle(originURL))
}

func TestGet_MissThenHit(t *testing.T) {
	hits := 0
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer origin.Close()

	proxy := newProxy(t, origin.URL)

	// первый запрос → MISS
	rec1 := httptest.NewRecorder()
	proxy.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/products/1", nil))
	if got := rec1.Header().Get("X-Cache"); got != "MISS" {
		t.Fatalf("first request: want X-Cache MISS, got %q", got)
	}

	// второй такой же → HIT, origin больше не вызван
	rec2 := httptest.NewRecorder()
	proxy.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/products/1", nil))
	if got := rec2.Header().Get("X-Cache"); got != "HIT" {
		t.Fatalf("second request: want X-Cache HIT, got %q", got)
	}
	if hits != 1 {
		t.Fatalf("origin should be hit once, got %d", hits)
	}
}
```
Запусти — и ты сразу увидишь, какие из требований §21 проходят, а какие нет. Дальше по аналогии: разные query → разные записи, POST → BYPASS, `GET /__health`, origin down → 502.

## 6. Чек-лист «не повторять в следующий раз»

- [ ] Проверять `err` **сразу** после вызова, до использования результата.
- [ ] Файл конфига и опечатки в нём — проверять, что инструмент реально его подхватил (`golangci-lint config path`).
- [ ] Никогда не оставлять README пустым; писать его *по ходу*, а не в конце.
- [ ] На каждую фичу — хотя бы один тест на её наблюдаемое поведение.
- [ ] Перед «готово» прогнать `task lint && task test` и убедиться, что они вообще запускаются.
- [ ] Цикл, который что-то «оборачивает» по списку — проверить границы (off-by-one): дошёл ли до индекса 0.

## 7. Вердикт для junior-уровня

Базовый Go ты уверенно держишь: пакеты, конструкторы, валидация, table-driven тесты. Что мешает закрыть уровень начисто — это **дисциплина доведения до конца**: пустой README, неработающий конфиг, off-by-one в `Chain`, проглоченная ошибка. Это всё ловится одной привычкой.

**Growth vector (junior):** заведи правило «фича не готова без теста и без строчки в README». Один этот рефлекс убрал бы больше половины замечаний этого ревью.
