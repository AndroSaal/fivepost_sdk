package fivepost

import (
	"errors"
	"fmt"
	"math"

	"fivepost_sdk/pkg/fivepost/enum"
)

type ZoneTariff struct {
	BasicPrice      int
	OverloadKgPrice int
	DeliveryDays    int
}

type TariffResult struct {
	Price        float64
	DeliveryDays int
}

func defaultZoneTariffs() map[string]ZoneTariff {
	return map[string]ZoneTariff{
		"1":  {BasicPrice: 187, OverloadKgPrice: 18, DeliveryDays: 3},
		"2":  {BasicPrice: 220, OverloadKgPrice: 18, DeliveryDays: 3},
		"3":  {BasicPrice: 248, OverloadKgPrice: 19, DeliveryDays: 3},
		"4":  {BasicPrice: 286, OverloadKgPrice: 36, DeliveryDays: 6},
		"5":  {BasicPrice: 334, OverloadKgPrice: 48, DeliveryDays: 6},
		"6":  {BasicPrice: 321, OverloadKgPrice: 38, DeliveryDays: 6},
		"7":  {BasicPrice: 403, OverloadKgPrice: 54, DeliveryDays: 6},
		"8":  {BasicPrice: 423, OverloadKgPrice: 66, DeliveryDays: 9},
		"9":  {BasicPrice: 518, OverloadKgPrice: 113, DeliveryDays: 10},
		"10": {BasicPrice: 481, OverloadKgPrice: 70, DeliveryDays: 8},
		"11": {BasicPrice: 551, OverloadKgPrice: 70, DeliveryDays: 8},
		"12": {BasicPrice: 551, OverloadKgPrice: 117, DeliveryDays: 8},
		"13": {BasicPrice: 578, OverloadKgPrice: 194, DeliveryDays: 9},
	}
}

func (c *Client) SetZoneTariffs(z map[string]ZoneTariff) {
	c.tariffMu.Lock()
	defer c.tariffMu.Unlock()
	c.zones = z
}

func (c *Client) CalculationTariff(zone string, weightGrams int, amount float64, paymentType string, returned bool) (TariffResult, error) {
	if zone == "" {
		return TariffResult{}, errors.New("fivepost: tariff zone is required")
	}
	if weightGrams <= 0 {
		return TariffResult{}, errors.New("fivepost: weight must be > 0")
	}
	if amount > 0 && paymentType == enum.PaymentPrepayment {
		return TariffResult{}, errors.New("fivepost: amount with PREPAYMENT is invalid (PHP SDK parity)")
	}

	c.tariffMu.RLock()
	z, ok := c.zones[zone]
	c.tariffMu.RUnlock()
	if !ok {
		return TariffResult{}, fmt.Errorf("fivepost: unknown tariff zone %q", zone)
	}

	wb := c.WeightBasicKg
	if wb <= 0 {
		wb = 3
	}

	kg := float64(weightGrams) / 1000.0
	var base float64
	if kg > wb {
		extraKg := math.Ceil(kg - wb)
		base = float64(z.BasicPrice) + extraKg*float64(z.OverloadKgPrice)
	} else {
		base = float64(z.BasicPrice)
	}

	if returned {
		base += base * c.ReturnPercent
	}
	if amount > 0 {
		base += amount * c.ValuatedAmountPercent
	}
	switch paymentType {
	case enum.PaymentCashless:
		base += amount * c.CardPercent
	case enum.PaymentCash:
		base += amount * c.CashPercent
	}

	return TariffResult{
		Price:        math.Round(base*100) / 100,
		DeliveryDays: z.DeliveryDays,
	}, nil
}
