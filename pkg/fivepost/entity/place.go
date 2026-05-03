package entity

import (
	"errors"
	"fmt"
)

type Place struct {
	ID       string  `json:"senderCargoId"`
	Barcode  string  `json:"-"`
	Currency string  `json:"currency"`
	Price    float64 `json:"price"`
	Height   int     `json:"height"`
	Length   int     `json:"length"`
	Width    int     `json:"width"`
	Weight   int     `json:"weight"`
	VAT      int     `json:"vat"`
	Items    []Item  `json:"-"`
}

func (p *Place) CargoPayload() (map[string]any, error) {
	switch {
	case p.ID == "":
		return nil, errors.New("entity.Place: id (sender cargo) is required")
	case p.Barcode == "":
		return nil, errors.New("entity.Place: barcode is required")
	case p.Currency == "":
		return nil, errors.New("entity.Place: currency is required")
	case p.Price == 0:
		return nil, errors.New("entity.Place: price is required")
	}
	if p.Height == 0 || p.Length == 0 || p.Width == 0 || p.Weight == 0 {
		return nil, fmt.Errorf("entity.Place: dimensions and weight must be non-zero")
	}

	if len(p.Items) == 0 {
		return nil, errors.New("entity.Place: at least one Item is required")
	}
	products := make([]map[string]any, 0, len(p.Items))
	for i := range p.Items {
		pm, err := p.Items[i].ProductValuePayload()
		if err != nil {
			return nil, err
		}
		products = append(products, pm)
	}

	return map[string]any{
		"senderCargoId": p.ID,
		"barcodes": []map[string]any{
			{"value": p.Barcode},
		},
		"currency":      p.Currency,
		"price":         p.Price,
		"height":        p.Height,
		"length":        p.Length,
		"width":         p.Width,
		"weight":        p.Weight,
		"vat":           p.VAT,
		"productValues": products,
	}, nil
}
