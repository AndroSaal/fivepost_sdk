# FivePost SDK (Go)

Клиент к HTTP API 5Post по мотивам [lapaygroup/fivepost-sdk](https://github.com/lapaygroup/fivepost-sdk) для PHP.

## Требования

- Go 1.22+

## Установка

В корне своего модуля:

```bash
go get fivepost_sdk
```

Если репозиторий локальный или опубликован под другим путём, укажите его в `go.mod` через `replace` или импортируйте актуальный module path из `go.mod` этого проекта.

## Быстрый старт

```go
import "fivepost_sdk/pkg/fivepost"

cl, err := fivepost.NewClient(os.Getenv("FIVEPOST_API_KEY"))
if err != nil {
    log.Fatal(err)
}

var result map[string]any
err = cl.GetPvzList(context.Background(), 0, 100, &result)
```

По умолчанию используется боевой хост `fivepost.BaseURLProduction`. Для препрода передайте `fivepost.WithBaseURL(fivepost.BaseURLPreprod)`.

## Конфигурация клиента

Отдельной структуры «Config» нет: настройка делается через **функциональные опции** `fivepost.Option`, которые передаются в `fivepost.NewClient(apiKey, opts...)`.

| Опция | Назначение |
|--------|------------|
| `WithBaseURL(url string)` | Базовый URL API (без завершающего `/`). |
| `WithHTTPClient(hc *http.Client)` | Свой HTTP-клиент (таймауты, прокси, кастомный `Transport`, моки в тестах). |
| `WithLogger(l fivepost.Logger)` | Подключение логгера (см. ниже). |
| `WithTokenStorage(ts fivepost.TokenStorage)` | Хранение JWT между запусками (файл, Redis и т.д.). |

После создания клиента можно задать поля `Client` напрямую (например, коэффициенты для `CalculationTariff`: `ReturnPercent`, `ValuatedAmountPercent` и др.) или вызвать `SetZoneTariffs` для своей таблицы зон.

### Интерфейс логгера

Пакет объявляет контракт `fivepost.Logger`:

```go
type Logger interface {
    Debug(msg string, args ...any)
    Info(msg string, args ...any)
    Warn(msg string, args ...any)
    Error(msg string, args ...any)
}
```

Аргументы после `msg` — пары «ключ, значение» в стиле structured logging (как у `slog`).

**Подключение стандартного `log/slog`:** оберните ваш `*slog.Logger` в `fivepost.SlogLogger`:

```go
slogLog := slog.New(slog.NewJSONHandler(os.Stdout, nil))

cl, err := fivepost.NewClient(
    apiKey,
    fivepost.WithLogger(fivepost.SlogLogger{L: slogLog}),
)
```

**Свой адаптер:** реализуйте четыре метода интерфейса `Logger` и передайте экземпляр в `WithLogger`. Так можно подключить Zap, Zerolog, обёртку над PSR-3 на стороне сервиса и т.д.

### Интерфейс хранилища JWT

```go
type TokenStorage interface {
    Load(ctx context.Context) (token string, err error)
    Save(ctx context.Context, token string) error
}
```

Если хранилище не задано, токен живёт только в памяти процесса. Для файла на диске используйте `fivepost.FileTokenStorage{Path: "/path/to/jwt.txt"}` и `WithTokenStorage`. При отсутствии файла `Load` должен вернуть `fivepost.ErrNoToken`.

## Контекст и ошибки

Все HTTP-методы принимают `context.Context` — через него задаются таймауты и отмена.

Ошибки API разбора удобно проверять через `fivepost.AsFivePostError(err)` — в структуре `FivePostError` есть текст, HTTP-код и сырое тело ответа.

## Сущности и enum

- `pkg/fivepost/entity` — заказ, склад, место, товар, рабочие часы; для создания заказов используйте `Order.PartnerOrderPayload()` и методы `CreateOrders` / `CreateOrdersV1`.
- `pkg/fivepost/enum` — типы оплаты, undeliverable, коды статусов, `enum.IsFinal`.

## Пример

Подробно с комментариями к логгеру и опциям конфигурации: [examples/main.go](examples/main.go).

```bash
export FIVEPOST_API_KEY=ваш_ключ
go run ./examples
```
