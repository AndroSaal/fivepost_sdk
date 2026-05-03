package main

// Пример использования SDK 5Post.
//
// Ниже показано:
//   1) Как подключить логгер через интерфейс fivepost.Logger.
//   2) Как сконфигурировать клиент опциями NewClient (базовый URL, HTTP-клиент, логгер, хранилище JWT).

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"os"
	"time"

	"fivepost_sdk/pkg/fivepost"
	"fivepost_sdk/pkg/fivepost/entity"
	"fivepost_sdk/pkg/fivepost/enum"
)

func main() {
	apiKey := os.Getenv("FIVEPOST_API_KEY")
	if apiKey == "" {
		log.Fatal("укажите FIVEPOST_API_KEY")
	}

	// -------------------------------------------------------------------------
	// Интерфейс fivepost.Logger
	// -------------------------------------------------------------------------
	// Клиент принимает любую реализацию Logger (Debug/Info/Warn/Error с парами key/value).
	// Готовая обёртка над стандартным пакетом — fivepost.SlogLogger: передайте *slog.Logger.
	//
	// Пример:
	//   customLog := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	//   fivepost.WithLogger(fivepost.SlogLogger{L: customLog})
	//
	// Свой логгер: объявите тип с методами Debug, Info, Warn, Error с такими же сигнатурами
	// и передайте его в WithLogger — например, адаптер к Zap или к корпоративному логгеру.
	customLog := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// -------------------------------------------------------------------------
	// Конфигурация клиента (fivepost.Option)
	// -------------------------------------------------------------------------
	// NewClient(apiKey, opts...) не принимает отдельную структуру Config: всё задаётся опциями.
	//
	//   fivepost.WithBaseURL(...)     — хост API (препрод или свой); по умолчанию BaseURLProduction.
	//   fivepost.WithHTTPClient(...)  — свой *http.Client (таймаут 30s, прокси, кастомный RoundTripper для тестов).
	//   fivepost.WithLogger(...)      — см. интерфейс Logger выше.
	//   fivepost.WithTokenStorage(...) — персистентность JWT; см. блок ниже.
	//
	// Опции можно комбинировать в любом порядке.
	opts := []fivepost.Option{
		fivepost.WithBaseURL(fivepost.BaseURLPreprod),
		fivepost.WithLogger(fivepost.SlogLogger{L: customLog}),
		// fivepost.WithHTTPClient(&http.Client{Timeout: 45 * time.Second}),
	}

	// -------------------------------------------------------------------------
	// Интерфейс fivepost.TokenStorage (опционально)
	// -------------------------------------------------------------------------
	// Чтобы JWT переживал перезапуск процесса, реализуйте TokenStorage (Load/Save с context)
	// или используйте fivepost.FileTokenStorage{Path: "/secure/path/jwt.txt"}.
	//
	// Пример включения файлового хранилища:
	//   store := &fivepost.FileTokenStorage{Path: os.TempDir() + "/fivepost_jwt.txt"}
	//   opts = append(opts, fivepost.WithTokenStorage(store))
	//
	// Без WithTokenStorage токен хранится только в памяти клиента.

	cl, err := fivepost.NewClient(apiKey, opts...)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	var pvz map[string]json.RawMessage
	if err := cl.GetPvzList(ctx, 0, 5, &pvz); err != nil {
		if fp, ok := fivepost.AsFivePostError(err); ok {
			log.Fatalf("ошибка API: %s (http=%d) raw=%s", fp.Message, fp.HTTPCode, fp.RawResponse)
		}
		log.Fatal(err)
	}
	customLog.Info("pickuppoints/query ok", "fields", jsonKeys(pvz))

	order := &entity.Order{
		SenderOrderID:    "demo-" + time.Now().Format("150405"),
		BrandName:        "Demo",
		ClientOrderID:    "ORD-DEMO-1",
		ClientName:       "Иванов Иван",
		ClientPhone:      "+79001234567",
		ReceiverLocation: "00598559-f57b-4e23-9891-0d6f60bc455c",
		SenderLocation:   "WH001",
		Undeliverable:    enum.UndeliverableReturn,
		Cost: entity.OrderCost{
			PaymentValue:    0,
			PaymentCurrency: "RUB",
			PaymentType:     enum.PaymentPrepayment,
			Price:           1000,
			PriceCurrency:   "RUB",
		},
		Places: []entity.Place{
			{
				ID:       "11300000294",
				Barcode:  "32270000000001",
				Currency: "RUB",
				Price:    1000,
				Height:   20,
				Length:   130,
				Width:    60,
				Weight:   100000,
				VAT:      20,
				Items: []entity.Item{
					{Name: "Тестовый товар", Price: 1000, VAT: 20, Quantity: 1},
				},
			},
		},
	}

	var createResp any
	if err := cl.CreateOrdersV1(ctx, []*entity.Order{order}, &createResp); err != nil {
		var fp *fivepost.FivePostError
		if errors.As(err, &fp) {
			log.Printf("демо: ответ API с ошибкой (часто из‑за тестовых данных): %v", fp)
			return
		}
		log.Fatal(err)
	}
	customLog.Info("createOrder", "response", createResp)
}

func jsonKeys(m map[string]json.RawMessage) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
