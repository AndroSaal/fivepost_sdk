package entity

import (
	"errors"
	"fmt"
)

type Item struct {
	Barcode       *string `json:"barcode,omitempty"`
	CodeGTD       *string `json:"codeGTD,omitempty"`
	CodeTNVED     *string `json:"codeTNVED,omitempty"`
	OriginCountry *string `json:"originCountry,omitempty"`
	VendorCode    *string `json:"vendorCode,omitempty"`
	ProductValues *string `json:"productValues,omitempty"`
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	Currency      string  `json:"currency,omitempty"`
	VAT           int     `json:"vat"`
	Quantity      int     `json:"value"`
}

func (i *Item) ProductValuePayload() (map[string]any, error) {
	if i.Name == "" {
		return nil, errors.New("entity.Item: name is required")
	}
	if i.Quantity == 0 {
		return nil, errors.New("entity.Item: quantity (value) must be non-zero")
	}
	m := map[string]any{
		"name":  i.Name,
		"price": i.Price,
		"value": i.Quantity,
		"vat":   i.VAT,
	}
	if i.Currency != "" {
		m["currency"] = i.Currency
	}
	if i.Barcode != nil && *i.Barcode != "" {
		m["barcode"] = *i.Barcode
	}
	if i.CodeGTD != nil && *i.CodeGTD != "" {
		m["codeGTD"] = *i.CodeGTD
	}
	if i.CodeTNVED != nil && *i.CodeTNVED != "" {
		m["codeTNVED"] = *i.CodeTNVED
		if i.Currency == "" {
			return nil, fmt.Errorf("entity.Item: currency is required when codeTNVED is set")
		}
		m["currency"] = i.Currency
	}
	if i.OriginCountry != nil && *i.OriginCountry != "" {
		m["originCountry"] = *i.OriginCountry
	}
	if i.VendorCode != nil && *i.VendorCode != "" {
		m["vendorCode"] = *i.VendorCode
	}
	if i.ProductValues != nil && *i.ProductValues != "" {
		m["productValues"] = *i.ProductValues
	}
	return m, nil
}
