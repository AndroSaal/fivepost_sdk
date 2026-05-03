package entity

import (
	"errors"
	"fmt"
	"time"
)

type Order struct {
	SenderOrderID string `json:"senderOrderId"`

	BrandName     string `json:"brandName"`
	ClientOrderID string `json:"clientOrderId"`
	ClientName    string `json:"clientName"`
	ClientPhone   string `json:"clientPhone"`
	ClientEmail   string `json:"clientEmail,omitempty"`

	ReceiverLocation    string `json:"receiverLocation,omitempty"`
	ReceiverLocationMDM string `json:"receiverLocationMDM,omitempty"`

	SenderLocation string  `json:"senderLocation"`
	ReturnLocation *string `json:"returnLocation,omitempty"`
	Undeliverable  string  `json:"undeliverableOption"`

	PlannedReceiveDate *time.Time `json:"-"`
	SenderCreateDate   *time.Time `json:"-"`
	ShipmentDate       *time.Time `json:"-"`

	Cost OrderCost `json:"cost"`

	Places []Place `json:"-"`
}

type OrderCost struct {
	PaymentValue         float64 `json:"paymentValue"`
	PaymentCurrency      string  `json:"paymentCurrency"`
	PaymentType          string  `json:"paymentType"`
	Price                float64 `json:"price"`
	PriceCurrency        string  `json:"priceCurrency"`
	DeliveryCost         float64 `json:"deliveryCost,omitempty"`
	DeliveryCostCurrency string  `json:"deliveryCostCurrency,omitempty"`
}

func formatAPIInstant(t time.Time) string {
	u := t.UTC()
	return u.Format("2006-01-02") + "T" + u.Format("15:04:05") + "Z"
}

func (o *Order) PartnerOrderPayload() (map[string]any, error) {
	if o.SenderOrderID == "" {
		return nil, errors.New("entity.Order: SenderOrderID is required")
	}
	if o.BrandName == "" || o.ClientOrderID == "" || o.ClientName == "" || o.ClientPhone == "" {
		return nil, errors.New("entity.Order: brand, client order id, name and phone are required")
	}
	if o.ReceiverLocation == "" && o.ReceiverLocationMDM == "" {
		return nil, errors.New("entity.Order: ReceiverLocation or ReceiverLocationMDM is required")
	}
	if o.SenderLocation == "" {
		return nil, errors.New("entity.Order: SenderLocation (warehouse) is required")
	}
	if o.Undeliverable == "" {
		return nil, errors.New("entity.Order: Undeliverable option is required")
	}
	if o.Cost.PaymentCurrency == "" || o.Cost.PaymentType == "" || o.Cost.PriceCurrency == "" {
		return nil, errors.New("entity.Order: cost currencies and payment type are required")
	}

	m := map[string]any{
		"senderOrderId":       o.SenderOrderID,
		"brandName":           o.BrandName,
		"clientOrderId":       o.ClientOrderID,
		"clientName":          o.ClientName,
		"clientPhone":         o.ClientPhone,
		"senderLocation":      o.SenderLocation,
		"undeliverableOption": o.Undeliverable,
		"cost": map[string]any{
			"paymentValue":    o.Cost.PaymentValue,
			"paymentCurrency": o.Cost.PaymentCurrency,
			"paymentType":     o.Cost.PaymentType,
			"price":           o.Cost.Price,
			"priceCurrency":   o.Cost.PriceCurrency,
		},
	}
	if o.ClientEmail != "" {
		m["clientEmail"] = o.ClientEmail
	}
	if o.ReceiverLocationMDM != "" {
		m["receiverLocationMDM"] = o.ReceiverLocationMDM
	} else {
		m["receiverLocation"] = o.ReceiverLocation
	}
	if o.ReturnLocation != nil && *o.ReturnLocation != "" {
		m["returnLocation"] = *o.ReturnLocation
	}
	if o.PlannedReceiveDate != nil {
		m["plannedReceiveDate"] = formatAPIInstant(*o.PlannedReceiveDate)
	}
	if o.SenderCreateDate != nil {
		m["senderCreateDate"] = formatAPIInstant(*o.SenderCreateDate)
	}
	if o.ShipmentDate != nil {
		m["shipmentDate"] = formatAPIInstant(*o.ShipmentDate)
	}
	cost := m["cost"].(map[string]any)
	if o.Cost.DeliveryCost != 0 {
		cost["deliveryCost"] = o.Cost.DeliveryCost
	}
	if o.Cost.DeliveryCostCurrency != "" {
		cost["deliveryCostCurrency"] = o.Cost.DeliveryCostCurrency
	}

	cargoes := make([]map[string]any, 0, len(o.Places))
	for i := range o.Places {
		cp, err := o.Places[i].CargoPayload()
		if err != nil {
			return nil, err
		}
		cargoes = append(cargoes, cp)
	}
	if len(cargoes) == 0 {
		return nil, fmt.Errorf("entity.Order: at least one Place is required")
	}
	m["cargoes"] = cargoes
	return m, nil
}
