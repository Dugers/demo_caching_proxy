# Code Review — Caching Reverse Proxy

> Учебный проект (Go CLI / HTTP reverse proxy с in-memory кэшем). Ветка `master`, ревью от 2026-06-25, роль ревьюера — senior engineer / ментор. Спецификация: `SPECIFICATION.md`.

Легенда серьёзности: 🔴 блокер · 🟠 важно · 🟡 мелочь/nit · 🟢 на будущее · ✅ сделано хорошо.

## 0. TL;DR

- **Оценка: 5 / 10** (для учебного проекта: архитектурные инстинкты на месте, но значимая часть обязательных требований спецификации не реализована или реализована неверно, а вспомогательная инфраструктура сломана).
- ✅ **Сильные стороны:** чистое разделение на слои (`cli → app → server → cache → repository`), кэш спрятан за интерфейсом с repository-абстракцией, аккуратные table-driven тесты в `cli` (92%) и `memory` (100%), минимум зависимостей (только `cobra`), корректный `RWMutex` + `Clone()` для безопасного чтения кэша.
- 🔴 **Главные проблемы (блокеры):**
  - Баг в `Chain` (`internal/server/run.go:17`) — recovery middleware **никогда не подключается**.
  - Не реализованы обязательные эндпоинты `GET /__health` и `DELETE /__cache` (`internal/server/run.go:24-25`).
  - Нет подкоманды `serve` — CLI не соответствует форме из спецификации (`caching-proxy serve --port ...`).
  - Ошибки origin отдают `500`/текст вместо `502 {"error":"bad_gateway"}` / `504 {"error":"gateway_timeout"}` (`handler.go:61-67,97-106`).
  - `X-Cache: BYPASS` для POST/PUT/PATCH/DELETE не выставляется (`handler.go:126-130`).
  - README пустой (0 строк), CI (`.github/workflows/ci.yml`) отсутствует, Dockerfile не собирается (опечатка `cachin-proxy`), конфиг линтера называется `.golanchi.yml` и **игнорируется** (`No config file detected`).
- 🟠 Пакет `server` имеет **0% покрытия** — и именно отсутствие HTTP-тестов скрыло почти все перечисленные выше дефекты поведения. Это главный вывод ревью.

## 1. Метрики

| Метрика | Значение | Примечание |
|---|---|---|
| Язык / сборка | Go 1.25, go modules, Taskfile | |
| Prod LOC / Test LOC | 594 / 536 | здоровое соотношение по объёму |
| Пакеты | 8 (`cmd`, `app`, `cli`, `server`, `cache`, `cache/repository/memory`, `domain`, `testutil`) | |
| Внешние зависимости | 1 прямая (`spf13/cobra`) | отлично, минимализм |
| Build (`go build ./...`) | ✅ pass | |
| `go vet ./...` | ✅ чисто | |
| Тесты (`go test ./...`) | ✅ pass | но покрытие неравномерное |
| Lint (`golangci-lint run`) | 3 находки + **конфиг не подхватился** | `.golanchi.yml` → `No config file detected` |
| `gofmt -l` | ✅ чисто | |

Покрытие по пакетам:

| Пакет | Coverage | Комментарий |
|---|---|---|
| `internal/cache/repository/memory` | 100.0% | ✅ образцово |
| `internal/cli` | 92.0% | ✅ хорошие table-driven тесты |
| `internal/cache` | 16.7% | покрыт только `buildKey`, не `Get/Set` |
| `internal/domain` | 10.0% | покрыт только `ClearHopByHop`; `Clone`, snapshot-конструкторы — нет |
| `internal/server` | **0.0%** | 🔴 ключевая бизнес-логика без тестов |
| `internal/app`, `cmd`, `testutil` | 0.0% | composition root / утилиты — приемлемо |

Линтер (на дефолтном конфиге, т.к. файл игнорируется):
```
memory/repository_test.go:118 errcheck: r.Set возврат не проверен
server/handler.go:42        errcheck: resp.Body.Close не проверен
memory/get.go:14            S1005: лишнее присваивание в blank identifier
```

**Что говорят цифры:** объём кода и тестов сбалансирован, сборка и `vet` чисты — фундамент аккуратный. Но покрытие сконцентрировано на «лёгких» пакетах (memory, cli), а самый сложный и рискованный пакет — `server` (проксирование, кэш-логика, заголовки, обработка ошибок) — не покрыт совсем. Это не случайность: почти все дефекты соответствия спецификации (раздел «Spec compliance») находятся именно там, где нет тестов.

## 2. Архитектура & структура

**Right-sizing: в самый раз, местами с лёгким перегибом.** Для задачи такого размера правильная точка на спектре — *стандартный layered* с одной портовой абстракцией (кэш), что автор и сделал. Размещение по слоям корректное, направление зависимостей однонаправленное (`cmd → app → server/cli → cache → repository → domain`), циклов нет.

```
cmd/caching-proxy ──> internal/app ──> internal/server ──> internal/cache ──> repository/memory
                          │                  │                                      │
                          └──> internal/cli  └──────────────> internal/domain <─────┘
```

✅ Кэш за интерфейсом (`cache.Repository`, `server.CacheService`) — ровно как просит спецификация §18, и интерфейс определён на стороне потребителя (идиоматично для Go).
✅ `app` как composition root, `domain.ResponseSnapshot` как общий value-объект.

🟡 Дробление пакета `cache` на файлы `get.go`/`set.go`/`service.go`/`key_builder.go` по одному методу — это уже микро-оверинжиниринг: четыре файла на ~25 строк. Для Go идиоматичнее один `service.go`. То же в `repository/memory`. Не ошибка, но «структура крупнее проблемы».
🟡 Отсутствует слой `config` из рекомендованной структуры (§17) — для текущего объёма параметров это ОК, отмечаю как осознанное упрощение.

## 3. Design & patterns

✅ Repository + Service вокруг кэша — уместный паттерн, реальная подмена реализации (memory → Redis) предусмотрена интерфейсом.
✅ DI через конструкторы (`server.New`, `cache.New`, `cli.New(App)`), `Client`-интерфейс в `server` (`server.go:13`) открывает путь к тестам с фейковым HTTP-клиентом.

🟠 `Server` — «god-объект» с разнородными публичными методами: `DoRequest`, `WriteResponse`, `WriteInternal`, `WriteBadGateway`, `MethodIsCacheable`, `NewHandle` (`handler.go`). Все экспортированы без необходимости — это внутренние помощники одного хендлера. Стоит сделать их приватными и/или вынести запись ответов в отдельный «responder».
🟠 Интерфейс `CacheService` (`server.go:9`) урезан до `Get/Set` — нет `Clear`, поэтому реализовать `DELETE /__cache` нечем. Спецификация §18 закладывала `Delete`/`Clear` именно под это.

## 4. Domain modeling

Для CRUD-прокси богатый домен не нужен — анемичная модель здесь уместна, так что DDD не навязываю. `ResponseSnapshot` — разумный value-объект с честным `Clone()` (`request.go:27`). ✅

🟡 Один и тот же тип `ResponseSnapshot` используется и для запроса (`NewSnapFromRequest`, `Status:0`), и для ответа. Имя `ResponseSnapshot` для объекта-запроса вводит в заблуждение (`reqSnap *domain.ResponseSnapshot`). Либо два типа, либо нейтральное имя `HTTPSnapshot`.
🟡 TTL хранится отдельной картой `ttls` (`memory/repository.go:11`), хотя спецификация §9 предлагала `CreatedAt time.Time` внутри записи. Текущий вариант работает, но параллельные карты легче рассинхронизировать.

## 5. Error handling & robustness

🔴 **Потенциальная nil-panic в `DoRequest` (`handler.go:18-34`):** заголовки копируются в `req.Header` *до* проверки `err`. Если `http.NewRequestWithContext` вернёт ошибку (например, неподдерживаемый метод), `req == nil` → паника при `req.Header[k]`. Проверку `err` нужно поднять сразу после конструктора.

🔴 **Маппинг ошибок origin не соответствует §14.** Любая ошибка `s.client.Do` уходит в `WriteInternal` → `500` с телом `error: ...` (text/plain). Спецификация требует `502 {"error":"bad_gateway"}` для недоступности и `504 {"error":"gateway_timeout"}` для таймаута (различать через `errors.Is(err, context.DeadlineExceeded)` / `os.IsTimeout`).

🟠 `DoRequest` при `ctx.Err() != nil` возвращает `(nil, nil)` (`handler.go:30-32`), что хендлер затем трактует как «origin не ответил» → 502. Семантика «ошибка проглочена и превращена в nil» — антипаттерн; верните типизированную ошибку.
🟠 hop-by-hop удаляются только из **запроса** (`handler.go:93`), но §12 требует удалять их и из **ответа** origin перед отдачей клиенту (`Connection`, `Transfer-Encoding`, ...). Сейчас они копируются как есть в `WriteResponse`.
🟡 `resp.Body.Close()` без проверки ошибки (`handler.go:42`, errcheck-находка) — для тела ответа обычно ок, но линтер прав; оберните в `defer func(){ _ = resp.Body.Close() }()` осознанно.

✅ Валидация входа в `cli` (порт, URL-схема, host, диапазон ttl) — аккуратная и протестированная.

## 6. Testing

✅ `memory` (100%) и `cli` (92%) — table-driven, детерминированы, с осмысленными negative-кейсами (границы порта, ttl, схемы URL). Это уровень уверенного middle по тестам.
✅ `testutil.Ptr` — разумный helper для табличных тестов.

🔴 **`internal/server` — 0%.** Не покрыто ничего из обязательного списка §21 «HTTP tests через httptest»: MISS→HIT, разные query → разные записи, POST→BYPASS, `DELETE /__cache`, `GET /__health`, origin error → 502. Именно эти тесты поймали бы баги `Chain`, BYPASS, 502/504 и отсутствующие эндпоинты. **Это и есть корневая причина большинства дефектов ревью.**
🟠 `domain.Clone` и snapshot-конструкторы (10%) не покрыты, хотя `Clone` критичен для потокобезопасности.
🟡 В `repository_test.go:118` `r.Set` без проверки ошибки (errcheck). В `key_builder_test.go` тест-кейсы с «query params» используют невалидный URL без `?` — на проверку конкатенации это не влияет, но кейсы стоит сделать реалистичными.

Как ты и сам отметил — тесты `server` стоит написать. Конкретный шаблон (фейковый origin через `httptest.NewServer`, фейковый `Client`) — в `review_junior.md` §5 и `review_middle.md` §6.

## 7. Style & idioms

🔴 **Конфиг линтера не работает.** Файл назван `.golanchi.yml` вместо `.golangci.yml` → `golangci-lint config path` сообщает `No config file detected`. Все требования §22 (errcheck/govet/staticcheck/unused/ineffassign/revive/gofumpt/goimports) фактически **не применяются**. Внутри файла к тому же опечатки: `version '2'` (нет двоеточия), `ineffasing` → `ineffassign`, `revire` → `revive`.
🟠 Экспорт служебных методов `Server` (см. §3) — не идиоматично; в Go экспортируют только то, что часть API пакета.
🟡 `gofmt` чист — хорошо. Но без работающего `gofumpt`/`goimports` это не гарантировано на будущее.

## 8. Documentation

🔴 **README пустой (0 строк).** Спецификация §26 и критерий готовности §27 («README позволяет другому человеку запустить проект без объяснений») не выполнены. Это самый дешёвый по стоимости и самый заметный по доверию пробел.
🟡 Нет doc-комментариев на экспортируемых символах (revive `exported` в конфиге был осознанно отключён — ОК как решение, но раз конфиг не работает, отключение тоже не действует).

## 9. Security

Для локального учебного прокси поверхность мала — без алармизма. ✅ Нет хардкод-секретов, нет инъекций, `cobra` без known CVE.
🟡 Прокси безусловно форвардит на `origin` любой путь — для учебного проекта нормально; в проде это open-proxy-риск, стоит хотя бы упомянуть в «ограничениях» README.

## 10. Dependencies & build

✅ Одна прямая зависимость (`cobra`), есть `go.sum`, версии запинены. Супплай-чейн чистый.
🔴 **Dockerfile не соберётся:** `COPY --from=builder /app/cachin-proxy` (`Dockerfile:15`) — опечатка, бинарь называется `caching-proxy`. `docker build` упадёт. Спецификация §24 и `task docker-build` не работают.
🟠 **CI отсутствует** — нет `.github/` вовсе. Спецификация §25 (lint+test+build в GitHub Actions) не выполнена.
🟡 `Taskfile.yml:20` — `decs:` вместо `desc:` в задаче `check`. `build: go build cmd/caching-proxy` без `./` — нестабильный путь сборки.

## 11. Data & reliability

Состояние — только in-memory кэш, персистентности нет, поэтому атомарность записи на диск N/A.
✅ Конкурентность: `RWMutex`, чтение под `RLock` с возвратом `Clone()` — корректно и без гонок (подтверждаю: мутация `X-Cache` в хендлере идёт по клону, общий объект не портится).
🟡 В `memory.Get` протухшая запись удаляется через отдельный `Lock` после `RUnlock` (`get.go:21-26`) — корректно, но между разблокировкой и удалением возможен лишний повторный поход в origin у параллельных читателей. Для учебного проекта приемлемо; отметить как известный лимит.
🟡 TTL в секундах (`int`) с гранулярностью `time.Now().Unix()` — спецификация §10 ожидала формат `60s`/`5m` (`time.Duration`). Функционально близко, но формат не совпадает.

## 12. Observability & operations

✅ `slog` подключён, логируются старт/origin/port, cache hit/miss (через Debug), ошибки.
🔴 **Logging middleware не пишет status code** (`middlewares.go:15-23`), хотя §20 явно требует wrapper над `http.ResponseWriter` для получения статуса. Поле «Remote address» логирует `origin+r.URL.RequestURI()` вместо `r.RemoteAddr` — это адрес назначения, а не клиента.
🔴 **Recovery middleware не подключён** из-за бага `Chain` (см. §5 senior-файла) и к тому же отдаёт `text/plain "Internal Server Error"` вместо `{"error":"internal_server_error"}` (§20).
✅ Graceful shutdown по SIGINT/SIGTERM с таймаутом 5s реализован корректно (`run.go:60-81`).

## 13. Spec / requirements compliance

| Требование | Статус | Примечание |
|---|---|---|
| §3 CLI `serve --port --origin`, обязательность | ⚠️ частично | флаги и валидация есть, но **нет подкоманды `serve`** |
| §3 валидация порт/origin | ✅ | хорошо покрыто тестами |
| §4 `DELETE /__cache` → `{"status":"cleared"}` | 🔴 не реализовано | эндпоинт не зарегистрирован |
| §5 `GET /__health` → `{"status":"ok"}` | 🔴 не реализовано | проксируется на origin |
| §6 базовое проксирование | ✅ | работает |
| §7 методы GET/HEAD/POST/PUT/PATCH/DELETE | ✅ | проксируются |
| §7 кэшировать только GET/HEAD | ✅ | `MethodIsCacheable` |
| §8 ключ = method+path+query | ✅ | через `RequestURI()` |
| §8 `Accept-Encoding: identity` | ✅ | `handler.go:94` |
| §9 хранить status/headers/body/время | ⚠️ | время хранится отдельной картой, не в записи |
| §9 потокобезопасность, RWMutex | ✅ | корректно |
| §10 TTL, формат `60s`/`5m` | ⚠️ | TTL есть, но в секундах-int, не duration |
| §11 `X-Cache: HIT/MISS` | ✅ | работает |
| §11 `X-Cache: BYPASS` для POST/PUT/PATCH/DELETE | 🔴 не реализовано | выставляется MISS |
| §12 удаление hop-by-hop из ответа | 🔴 | удаляются только из запроса |
| §13 проброс request body | ✅ | `bytes.NewReader(reqSnap.Body)` |
| §14 502 `bad_gateway` / 504 `gateway_timeout` | 🔴 не реализовано | отдаётся 500/text |
| §15 `--timeout`, default 10s | 🔴 не реализовано | флага нет, таймаут захардкожен 5s |
| §16 graceful shutdown SIGINT/SIGTERM, 5s | ✅ | реализовано |
| §18 кэш за интерфейсом | ✅ | есть (без `Clear`) |
| §19 логирование slog | ⚠️ | без status code |
| §20 logging middleware | ⚠️ | без status code, неверный remote addr |
| §20 recovery middleware | 🔴 | не подключён + неверное тело |
| §21 unit tests (key/hop-by-hop/TTL/memory) | ✅ | покрыто |
| §21 HTTP tests через httptest | 🔴 не реализовано | 0% в `server` |
| §22 golangci-lint конфиг | 🔴 | файл назван неверно, игнорируется |
| §23 Taskfile | ⚠️ | есть, опечатка `decs` |
| §24 Dockerfile | 🔴 | не собирается (опечатка `cachin-proxy`) |
| §25 GitHub Actions CI | 🔴 не реализовано | нет `.github/` |
| §26 README | 🔴 | пустой |

**Итог соответствия:** ядро (проксирование + кэш GET с TTL и HIT/MISS) работает, но ~10 обязательных пунктов спецификации не выполнены или выполнены неверно, включая 2 обязательных эндпоинта, форму CLI, коды ошибок origin, BYPASS, recovery, README, CI и Docker.

## 14. Performance & scalability

Адекватна задаче. ✅ O(1) доступ к кэшу по ключу, без N+1 и лишних копий сверх необходимого `Clone`. Память кэша не ограничена (нет вытеснения/максимального размера) — для учебного проекта норм, отметить как известный лимит.

## 15. Prioritized plan

**Now (дёшево, высокий эффект — почти всё это «починить за вечер»):**
1. 🔴 Починить `Chain` (`run.go:17`): цикл должен идти до `i >= 0`, иначе первый middleware (recovery) не работает.
2. 🔴 Переименовать `.golanchi.yml` → `.golangci.yml` и исправить опечатки внутри (`ineffasing`, `revire`, `version: '2'`). Прогнать `task lint`, починить 3 находки errcheck/staticcheck.
3. 🔴 Исправить Dockerfile (`cachin-proxy` → `caching-proxy`).
4. 🔴 Написать README (§26): запуск локально/Docker, примеры, проверка HIT/MISS, очистка кэша, ограничения.
5. 🔴 Поднять nil-проверку `err` в `DoRequest` до копирования заголовков.

**Next (соответствие спецификации — основная работа):**
6. 🔴 Зарегистрировать `GET /__health` и `DELETE /__cache` (добавить `Clear()` в интерфейс и репозиторий).
7. 🔴 Добавить подкоманду `serve` и флаг `--timeout` (duration); TTL принимать как `time.Duration`.
8. 🔴 Корректные ответы origin-ошибок: 502/504 + JSON-тело; recovery — JSON `{"error":"internal_server_error"}`.
9. 🔴 `X-Cache: BYPASS` для не-кэшируемых методов; удаление hop-by-hop из ответа.
10. 🔴 HTTP-тесты `server` через `httptest` (весь список §21) + status-code wrapper в logging middleware.
11. 🟠 Добавить `.github/workflows/ci.yml` (lint+test+build).

**Later (качество/полировка):**
12. 🟡 Сделать служебные методы `Server` приватными; разнести «responder».
13. 🟡 Объединить `get.go/set.go` в один файл на пакет; переименовать `ResponseSnapshot` для запроса.
14. 🟢 Ограничение размера кэша / вытеснение; хранить `CreatedAt` внутри записи.

## Conclusion

Это крепкий учебный проект с правильными **инстинктами**: слои, интерфейс-порт для кэша, DI через конструкторы, потокобезопасный кэш с `Clone`, и местами — образцовые table-driven тесты (`memory` 100%, `cli` 92%). Видно, что ты умеешь проектировать границы и писать хорошие тесты *когда садишься их писать*.

Главный урок этого ревью один и он совпадает с твоим собственным наблюдением: **отсутствие HTTP-тестов в `server` — это не просто «недокрытие», это причина, по которой почти все дефекты соответствия спецификации остались незамеченными**. `Chain`-баг, пропавший BYPASS, неверные 502/504, отсутствующие `/__health` и `/__cache` — каждый из них упал бы на первом же `httptest`. Тесты здесь — не формальность, а инструмент, который поймал бы за тебя 8 из ~10 пунктов невыполненной спецификации.

**Growth vector:** прежде чем считать фичу готовой — пиши хотя бы один end-to-end тест на её наблюдаемое поведение (статус, заголовок, тело). Для HTTP это `httptest.NewServer` как фейковый origin + `httptest.NewRecorder`. Это твой единственный самый высокоэффективный навык на следующий проект.

Детальные разборы по уровням: **`review_junior.md`** (корректность, баги, первые тесты), **`review_middle.md`** (границы, контракты, стратегия ошибок, тестируемость), **`review_senior.md`** (right-sizing, надёжность, эволюция, экономика, merge-блокеры).
