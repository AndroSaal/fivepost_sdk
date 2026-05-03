package fivepost

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"fivepost_sdk/pkg/fivepost/entity"
)

type PvzQuery struct {
	PageSize   int `json:"pageSize"`
	PageNumber int `json:"pageNumber"`
}

func (c *Client) GetPvzList(ctx context.Context, pageNumber, pageSize int, out any) error {
	payload := PvzQuery{PageSize: pageSize, PageNumber: pageNumber}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/pickuppoints/query", payload, out)
}

func (c *Client) AddWarehouses(ctx context.Context, warehouses []map[string]any, out any) error {
	return c.doJSON(ctx, http.MethodPost, "/api/v1/warehouse", warehouses, out)
}

func (c *Client) AddWarehousesEntities(ctx context.Context, ww []*entity.Warehouse, out any) error {
	list := make([]map[string]any, 0, len(ww))
	for _, w := range ww {
		if w == nil {
			return errors.New("fivepost: nil warehouse")
		}
		list = append(list, w.APIPayload())
	}
	return c.AddWarehouses(ctx, list, out)
}

func (c *Client) CreateOrders(ctx context.Context, orders []*entity.Order, out any) error {
	return c.createOrders(ctx, "/api/v3/orders", orders, out)
}

func (c *Client) CreateOrdersV1(ctx context.Context, orders []*entity.Order, out any) error {
	return c.createOrders(ctx, "/api/v1/createOrder", orders, out)
}

func (c *Client) createOrders(ctx context.Context, path string, orders []*entity.Order, out any) error {
	partner := make([]map[string]any, 0, len(orders))
	for _, o := range orders {
		if o == nil {
			return errors.New("fivepost: nil order")
		}
		m, err := o.PartnerOrderPayload()
		if err != nil {
			return err
		}
		partner = append(partner, m)
	}
	payload := map[string]any{"partnerOrders": partner}
	return c.doJSON(ctx, http.MethodPost, path, payload, out)
}

type OrderStatusQuery struct {
	SenderOrderID string `json:"senderOrderId,omitempty"`
	OrderID       string `json:"orderId,omitempty"`
}

func (c *Client) GetOrdersStatus(ctx context.Context, queries []OrderStatusQuery, out any) error {
	if len(queries) == 0 {
		return errors.New("fivepost: empty queries")
	}
	arr := make([]map[string]any, 0, len(queries))
	for i, q := range queries {
		m := map[string]any{}
		if q.OrderID != "" {
			m["orderId"] = q.OrderID
		}
		if q.SenderOrderID != "" {
			m["senderOrderId"] = q.SenderOrderID
		}
		if len(m) == 0 {
			return fmt.Errorf("fivepost: query[%d] has neither senderOrderId nor orderId", i)
		}
		arr = append(arr, m)
	}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/getOrderStatus", arr, out)
}

func (c *Client) GetOrdersStatusBySenderOrderIDs(ctx context.Context, ids []string, out any) error {
	arr := make([]map[string]any, len(ids))
	for i, id := range ids {
		arr[i] = map[string]any{"senderOrderId": id}
	}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/getOrderStatus", arr, out)
}

func (c *Client) GetOrdersStatusByOrderIDs(ctx context.Context, ids []string, out any) error {
	arr := make([]map[string]any, len(ids))
	for i, id := range ids {
		arr[i] = map[string]any{"orderId": id}
	}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/getOrderStatus", arr, out)
}

func (c *Client) GetOrderStatusesBySenderOrderID(ctx context.Context, senderOrderID string, out any) error {
	if senderOrderID == "" {
		return errors.New("fivepost: senderOrderID is required")
	}
	payload := map[string]any{"senderOrderId": senderOrderID}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/getOrderHistory", payload, out)
}

func (c *Client) GetOrderStatusesByOrderID(ctx context.Context, orderID string, out any) error {
	if orderID == "" {
		return errors.New("fivepost: orderID is required")
	}
	payload := map[string]any{"orderId": orderID}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/getOrderHistory", payload, out)
}

func (c *Client) GetOrderStatuses(ctx context.Context, senderOrderID, orderID string, out any) error {
	if senderOrderID == "" && orderID == "" {
		return errors.New("fivepost: senderOrderID or orderID is required")
	}
	payload := map[string]any{}
	if orderID != "" {
		payload["orderId"] = orderID
	}
	if senderOrderID != "" {
		payload["senderOrderId"] = senderOrderID
	}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/getOrderHistory", payload, out)
}

func (c *Client) GetReceiptsBySenderOrderIDs(ctx context.Context, senderOrderIDs []string, out any) error {
	if len(senderOrderIDs) == 0 {
		return errors.New("fivepost: empty senderOrderIDs")
	}
	payload := map[string]any{"senderOrderIds": senderOrderIDs}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/getReceipts/bySenderOrderIds", payload, out)
}

func (c *Client) GetReceiptsByOrderIDs(ctx context.Context, orderIDs []string, out any) error {
	if len(orderIDs) == 0 {
		return errors.New("fivepost: empty orderIDs")
	}
	payload := map[string]any{"orderIds": orderIDs}
	return c.doJSON(ctx, http.MethodPost, "/api/v1/getReceipts/byOrderIds", payload, out)
}

func (c *Client) GetLabelsBySenderOrderIDs(ctx context.Context, senderOrderIDs []string, format string) (*BinaryFile, error) {
	if len(senderOrderIDs) == 0 {
		return nil, errors.New("fivepost: empty senderOrderIDs")
	}
	path := "/api/v1/orderLabels/bySenderOrderId" + labelsFormatQuery(format)
	payload := map[string]any{"senderOrderIds": senderOrderIDs}
	return c.postBinary(ctx, path, payload)
}

func (c *Client) GetLabelsByOrderIDs(ctx context.Context, orderIDs []string, format string) (*BinaryFile, error) {
	if len(orderIDs) == 0 {
		return nil, errors.New("fivepost: empty orderIDs")
	}
	path := "/api/v1/orderLabels/byOrderId" + labelsFormatQuery(format)
	payload := map[string]any{"orderIds": orderIDs}
	return c.postBinary(ctx, path, payload)
}

func labelsFormatQuery(format string) string {
	format = strings.TrimSpace(format)
	if format == "" {
		return ""
	}
	return "?format=" + url.QueryEscape(format)
}

func (c *Client) postBinary(ctx context.Context, path string, payload map[string]any) (*BinaryFile, error) {
	status, hdr, body, payloadStr, err := c.sendJSON(ctx, http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}
	ct := hdr.Get("Content-Type")
	if isBinaryMIME(ct) {
		return &BinaryFile{
			ContentType: ct,
			FileName:    fileNameFromDisposition(hdr.Get("Content-Disposition")),
			Data:        append([]byte(nil), body...),
		}, nil
	}
	if err := handleResponse(status, ct, body, path, payloadStr, nil); err != nil {
		return nil, err
	}
	return nil, &FivePostError{
		Message:     "expected binary response",
		HTTPCode:    status,
		RawResponse: string(body),
	}
}

func isBinaryMIME(ct string) bool {
	mt, _, err := mime.ParseMediaType(ct)
	if err != nil {
		return false
	}
	switch mt {
	case "application/pdf", "application/zip", "application/octet-stream":
		return true
	default:
		return false
	}
}

func fileNameFromDisposition(cd string) string {
	_, params, err := mime.ParseMediaType(cd)
	if err != nil {
		return ""
	}
	if fn := params["filename"]; fn != "" {
		return fn
	}
	if fn := params["filename*"]; fn != "" {
		if i := strings.Index(fn, "''"); i >= 0 {
			return fn[i+2:]
		}
		return fn
	}
	return ""
}
