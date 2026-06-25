# Review для уровня Middle — Caching Reverse Proxy

> Фокус: дизайн внутри и между модулями, границы, контракты, стратегия ошибок, тестируемость. «Хорошо ли спроектировано и легко ли менять/тестировать?»
> Общая картина — в `review.md`, базовые баги — в `review_junior.md`.

## 1. Где ты уже думаешь как Middle

- ✅ **Порт-абстракция для кэша.** `cache.Repository` и `server.CacheService` определены *на стороне потребителя* (`server/server.go:9`, `cache/service.go:7`) — это правильное направление зависимости и идиоматичный Go. Реализация `memory` подменяема на Redis без правки потребителей.
- ✅ **`Client`-интерфейс** (`server/server.go:13`) — ты заранее заложил точку подмены HTTP-клиента, то есть думал о тестируемости на этапе дизайна. (Жаль, что не довёл до тестов — см. §6.)
- ✅ **`Clone()` на границе кэша** (`domain/request.go:27`) — ты понял, что отдавать наружу указатель на разделяемый объект под `RWMutex` опасно, и сделал копию. Это уже не junior-мышление.
- ✅ Composition root в `app` отделён от логики.

## 2. Границы и протекание абстракций

🟠 **`ResponseSnapshot` служит двум хозяевам.** Один тип описывает и запрос (`NewSnapFromRequest`, `Status: 0`, `handler.go:85`), и ответ (`NewSnapFromResponse`). Из-за этого по сигнатуре `DoRequest(ctx, reqSnap *domain.ResponseSnapshot)` непонятно, что внутри — запрос. Это лёгкая утечка семантики: тип говорит «ответ», а переменная — «запрос». Раздели на `RequestSnapshot`/`ResponseSnapshot` либо назови нейтрально (`HTTPMessage`).

🟠 **hop-by-hop чистятся не на той границе.** `ClearHopByHop()` вызывается на запросе (`handler.go:93`), но спецификация §12 говорит про **ответ** origin → клиенту. Сейчас заголовки ответа копируются «как есть» в `WriteResponse` (`handler.go:51-59`), включая `Transfer-Encoding`/`Connection`. Граница «origin → client» — именно то место, где их надо снимать.

🟠 **Запись ответа смешана с бизнес-логикой.** `WriteResponse/WriteInternal/WriteBadGateway` живут на `*Server` вперемешку с `DoRequest`. «Как мы пишем HTTP-ответ» — отдельная ответственность от «как мы ходим в origin и кэшируем». Вынеси responder, и хендлер станет читаемым на один экран.

## 3. Контракты и интерфейсы

🟠 **Контракт `CacheService` неполон относительно задачи.** `server.CacheService` (`server/server.go:9`) знает только `Get`/`Set`. Спецификация §18 закладывала `Get/Set/Delete/Clear` — `Clear` нужен для `DELETE /__cache`, которого сейчас нет именно потому, что контракт его не предусматривает. Контракт должен выражать *все* операции, которые требует домен задачи, а не только happy-path.

🟠 **Семантика «не найдено» размазана.** `Repository.Get` возвращает `(*ResponseSnapshot, error)` и для «нет в кэше» отдаёт `(nil, nil)`. Это рабочий, но не документированный контракт: вызывающий обязан знать, что `nil, nil` = miss. Зафиксируй это в комментарии к интерфейсу — «возвращает nil, если ключа нет или запись протухла». Иначе вторая реализация (Redis) легко нарушит негласное соглашение.

🟡 `error` в возврате `Get/Set` сейчас всегда `nil` (memory не может ошибиться). Это нормальный задел под Redis, но тогда стоит хотя бы прокомментировать, *когда* ошибка реальна.

## 4. Стратегия ошибок как система

Сейчас стратегия непоследовательна — каждый случай обрабатывается по-своему:

- ошибка `client.Do` → `WriteInternal` → **500 text/plain** (`handler.go:97-99`);
- `respSnap == nil` → `WriteBadGateway` → **502 text/plain** (`handler.go:102-106`);
- ctx отменён → `(nil, nil)` → тоже 502;
- спецификация §14 требует **502 `{"error":"bad_gateway"}`** и **504 `{"error":"gateway_timeout"}`** (JSON).

🔴 Соберись с единой моделью: типизированные ошибки на границе origin + одна функция маппинга в HTTP-ответ.
```go
var (
	ErrBadGateway     = errors.New("bad_gateway")
	ErrGatewayTimeout = errors.New("gateway_timeout")
)

func (s *Server) doOrigin(ctx context.Context, req *domain.ResponseSnapshot) (*domain.ResponseSnapshot, error) {
	resp, err := s.client.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err) {
			return nil, ErrGatewayTimeout
		}
		return nil, ErrBadGateway
	}
	...
}

// единая точка маппинга:
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrGatewayTimeout):
		writeJSON(w, http.StatusGatewayTimeout, map[string]string{"error": "gateway_timeout"})
	case errors.Is(err, ErrBadGateway):
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "bad_gateway"})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal_server_error"})
	}
}
```
Тот же `writeJSON` переиспользуется recovery-middleware и служебными эндпоинтами — стратегия становится единой, а не «per-call».

## 5. Гигиена абстракций

🟡 **Дробление на файлы-по-методу.** `cache/get.go`, `cache/set.go`, `cache/key_builder.go`, `cache/service.go` — четыре файла на ~25 строк. Это не «модульность», а шум: чтобы понять `Service`, надо открыть 4 вкладки. В Go один тип = один файл (`service.go`) — норма. То же в `repository/memory`.
🟠 **Экспорт без причины.** `DoRequest`, `WriteResponse`, `MethodIsCacheable`, `WriteInternal`, `WriteBadGateway` экспортированы, хотя это внутренняя кухня одного хендлера. Экспорт — это контракт пакета; не экспортируй то, что не часть API. Сделай приватными.
🟢 Параллельные карты `cache`+`ttls` (`memory/repository.go`) — это две структуры, которые обязаны меняться синхронно. Надёжнее одна `map[string]entry`, где `entry{ snap; expiresAt }` — инвариант «у записи всегда есть TTL» становится невозможно нарушить.

## 6. Тестирование — качество и пробелы покрытия

Ты сам обозначил это как слабое место, и диагноз верный. Конкретика, *какие ветки* не покрыты и почему важны:

| Непокрытая ветка | Почему важна | Тест |
|---|---|---|
| MISS → HIT (`handler.go:75-130`) | ядро всего проекта | `httptest`: 2 запроса, проверить `X-Cache` и что origin вызван 1 раз |
| разные query → разные записи | §8, легко сломать ключом | 2 запроса с `?lang=ru/en`, оба MISS |
| POST → BYPASS | §11, сейчас **баг** (MISS) | POST, проверить `X-Cache: BYPASS` и что не закэширован |
| origin error → 502/504 | §14, сейчас **баг** (500) | origin закрыт / `httptest` с задержкой > timeout |
| `/__health`, `/__cache` | §4-5, сейчас **не реализованы** | прямой запрос на эндпоинт |
| recovery middleware | §20, сейчас **не подключён** | хендлер с `panic`, ожидать 500 JSON |

Тестируемость у тебя заложена (есть `Client`-интерфейс), не хватает только **фейков**. Два подхода, оба валидны:
- **Фейковый origin** через `httptest.NewServer` — для интеграционных тестов хендлера (рекомендую как основной, шаблон — в `review_junior.md` §5).
- **Фейковый `Client`** (`type fakeClient struct{ resp *http.Response; err error }`) — для юнит-проверки маппинга ошибок 502/504 без реального сокета.

Пирамида: у тебя сейчас только «дно» (unit на `memory`/`cli`). Добавь средний слой (integration хендлера через `httptest`) — этого для проекта достаточно, e2e не нужен.

🟡 `key_builder_test.go` использует невалидные URL без `?` в «query»-кейсах — на проверку конкатенации не влияет, но сделай кейсы реалистичными, чтобы тест документировал настоящий формат ключа.

## 7. Приоритеты для middle-уровня

1. 🔴 Единая стратегия ошибок origin (типизированные ошибки + один маппер + `writeJSON`) — §14, recovery, служебные ответы разом.
2. 🔴 Достроить контракт `CacheService` (`Clear`) и реализовать `/__cache`, `/__health`.
3. 🔴 Integration-тесты хендлера через `httptest` (таблица выше).
4. 🟠 Снять hop-by-hop на границе ответа; вынести responder; приватизировать служебные методы.
5. 🟡 Разделить `RequestSnapshot`/`ResponseSnapshot`; объединить файлы-по-методу; одна `map[string]entry` вместо двух карт.

## 8. Вердикт для middle-уровня

Дизайн-инстинкты у тебя на middle-уровне: ты ставишь интерфейсы на правильной стороне, думаешь о подмене реализаций и о потокобезопасной отдаче данных. Не хватает **доведения дизайна до системности**: контракт должен покрывать все операции домена, стратегия ошибок должна быть одна на проект, а заложенная тестируемость — реализована в тестах, а не остаться потенциалом.

**Growth vector (middle):** проектируй *контракт от требований целиком* (выпиши все операции и все исходы — включая «не найдено», таймаут, panic — до кода) и сразу закрывай его тестами на каждый исход. Тогда «забытый BYPASS» и «забытый `/__cache`» становятся структурно невозможными.
