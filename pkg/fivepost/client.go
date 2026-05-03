package fivepost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	BaseURLProduction = "https://api-omni.x5.ru"
	BaseURLPreprod    = "https://api-preprod-omni.x5.ru"
)

type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client

	tokenStorage TokenStorage
	log          Logger

	jwtMu sync.Mutex
	jwt   string

	tariffMu sync.RWMutex
	zones    map[string]ZoneTariff

	ReturnPercent         float64
	ValuatedAmountPercent float64
	CardPercent           float64
	CashPercent           float64
	WeightBasicKg         float64
}

type Option func(*Client)

func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.HTTPClient = hc
		}
	}
}

func WithTokenStorage(ts TokenStorage) Option {
	return func(c *Client) {
		c.tokenStorage = ts
	}
}

func WithLogger(l Logger) Option {
	return func(c *Client) {
		if l != nil {
			c.log = l
		}
	}
}

func WithBaseURL(base string) Option {
	return func(c *Client) {
		if base != "" {
			c.BaseURL = strings.TrimRight(base, "/")
		}
	}
}

func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("fivepost: apiKey is required")
	}
	c := &Client{
		APIKey:     apiKey,
		BaseURL:    strings.TrimRight(BaseURLProduction, "/"),
		HTTPClient: &http.Client{Timeout: 300 * time.Second},
		log:        discardLogger{},

		zones:                 defaultZoneTariffs(),
		ReturnPercent:         0.19,
		ValuatedAmountPercent: 0.005,
		CardPercent:           0.0264,
		CashPercent:           0.0192,
		WeightBasicKg:         3,
	}
	for _, o := range opts {
		o(c)
	}
	if c.HTTPClient == nil {
		c.HTTPClient = &http.Client{Timeout: 300 * time.Second}
	}
	return c, nil
}

func (c *Client) SetJWT(token string) {
	c.jwtMu.Lock()
	defer c.jwtMu.Unlock()
	c.jwt = strings.TrimSpace(token)
}

func (c *Client) JWT(ctx context.Context) (string, error) {
	return c.bearer(ctx)
}

func (c *Client) bearer(ctx context.Context) (string, error) {
	now := time.Now()

	c.jwtMu.Lock()
	tok := c.jwt
	c.jwtMu.Unlock()
	if tok != "" && !tokenNeedsRefresh(tok, now) {
		return tok, nil
	}

	c.jwtMu.Lock()
	defer c.jwtMu.Unlock()

	if c.jwt != "" && !tokenNeedsRefresh(c.jwt, now) {
		return c.jwt, nil
	}

	if c.tokenStorage != nil {
		stored, err := c.tokenStorage.Load(ctx)
		if err != nil && !errors.Is(err, ErrNoToken) {
			return "", err
		}
		if err == nil && stored != "" && !tokenNeedsRefresh(stored, time.Now()) {
			c.jwt = stored
			return c.jwt, nil
		}
	}

	newTok, err := c.fetchJWT(ctx)
	if err != nil {
		return "", err
	}
	c.jwt = newTok
	if c.tokenStorage != nil {
		if err := c.tokenStorage.Save(ctx, newTok); err != nil {
			return "", err
		}
	}
	return c.jwt, nil
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func (c *Client) fetchJWT(ctx context.Context) (string, error) {
	form := url.Values{}
	form.Set("subject", "OpenAPI")
	form.Set("audience", "A122019!")
	path := "/jwt-generate-claims/rs256/1?apikey=" + url.QueryEscape(c.APIKey)

	var raw map[string]json.RawMessage
	if err := c.postFormUnauthenticated(ctx, path, form, &raw); err != nil {
		return "", err
	}
	jwtRaw, ok := raw["jwt"]
	if !ok {
		return "", &FivePostError{
			Message:     "jwt missing in response",
			HTTPCode:    http.StatusOK,
			RawResponse: string(mustJSON(raw)),
		}
	}
	var token string
	if err := json.Unmarshal(jwtRaw, &token); err != nil {
		return "", err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", errors.New("fivepost: empty jwt in response")
	}
	return token, nil
}

func (c *Client) postFormUnauthenticated(ctx context.Context, path string, form url.Values, out any) error {
	u := c.BaseURL + path
	bodyStr := form.Encode()
	if c.log != nil {
		c.log.Info("5post api request", "method", http.MethodPost, "path", path, "body", bodyStr)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(bodyStr))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if c.log != nil {
		c.log.Info("5post api response", "path", path, "status", resp.StatusCode, "body", string(respBody))
	}
	return handleResponse(resp.StatusCode, resp.Header.Get("Content-Type"), respBody, path, bodyStr, out)
}

func (c *Client) authorizedRequest(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Request, error) {
	token, err := c.bearer(ctx)
	if err != nil {
		return nil, err
	}
	u := c.BaseURL + path
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return req, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any, out any) error {
	var buf io.Reader
	var payloadStr string
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		payloadStr = string(b)
		buf = bytes.NewReader(b)
	}
	if c.log != nil {
		c.log.Info("5post api request", "method", method, "path", path, "body", payloadStr)
	}
	req, err := c.authorizedRequest(ctx, method, path, buf, "application/json")
	if err != nil {
		return err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if c.log != nil {
		c.log.Info("5post api response", "path", path, "status", resp.StatusCode, "body", string(respBody))
	}
	return handleResponse(resp.StatusCode, resp.Header.Get("Content-Type"), respBody, path, payloadStr, out)
}

func (c *Client) sendJSON(ctx context.Context, method, path string, payload any) (statusCode int, hdr http.Header, respBody []byte, payloadStr string, err error) {
	var buf io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, nil, "", err
		}
		payloadStr = string(b)
		buf = bytes.NewReader(b)
	}
	if c.log != nil {
		c.log.Info("5post api request", "method", method, "path", path, "body", payloadStr)
	}
	req, err := c.authorizedRequest(ctx, method, path, buf, "application/json")
	if err != nil {
		return 0, nil, nil, payloadStr, err
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return 0, nil, nil, payloadStr, err
	}
	defer resp.Body.Close()
	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, resp.Header, nil, payloadStr, err
	}
	if c.log != nil {
		c.log.Info("5post api response", "path", path, "status", resp.StatusCode, "body", string(respBody))
	}
	return resp.StatusCode, resp.Header, respBody, payloadStr, nil
}

func handleResponse(httpCode int, contentType string, body []byte, path, requestPayload string, out any) error {
	_ = requestPayload
	trim := strings.TrimSpace(string(body))
	if trim == "" || trim == "null" {
		return &FivePostError{
			Message:     fmt.Sprintf("empty response for %s", path),
			HTTPCode:    httpCode,
			RawResponse: string(body),
		}
	}
	if trim == "[]" && out != nil {
		return json.Unmarshal(body, out)
	}

	var probe map[string]json.RawMessage
	if err := json.Unmarshal(body, &probe); err != nil {
		return &FivePostError{
			Message:     fmt.Sprintf("invalid json for %s: %v", path, err),
			HTTPCode:    httpCode,
			RawResponse: string(body),
		}
	}

	if raw, ok := probe["fault"]; ok {
		var fault struct {
			FaultString string `json:"faultstring"`
		}
		_ = json.Unmarshal(raw, &fault)
		return &FivePostError{
			Message:     fault.FaultString,
			HTTPCode:    httpCode,
			RawResponse: string(body),
		}
	}
	if raw, ok := probe["error"]; ok {
		var msg string
		_ = json.Unmarshal(raw, &msg)
		var m string
		if mm, ok := probe["message"]; ok {
			_ = json.Unmarshal(mm, &m)
		}
		code := httpCode
		if st, ok := probe["status"]; ok {
			var n float64
			if err := json.Unmarshal(st, &n); err == nil {
				code = int(n)
			}
		}
		return &FivePostError{
			Message:     strings.TrimSpace(msg + ", " + m),
			HTTPCode:    code,
			RawResponse: string(body),
		}
	}
	if st, ok := probe["status"]; ok {
		var s string
		_ = json.Unmarshal(st, &s)
		if s != "" && !strings.EqualFold(s, "OK") && !strings.EqualFold(s, "ok") {
			desc := ""
			if d, ok := probe["description"]; ok {
				_ = json.Unmarshal(d, &desc)
			}
			id := ""
			if idr, ok := probe["id"]; ok {
				_ = json.Unmarshal(idr, &id)
			}
			return &FivePostError{
				Message:     strings.TrimSpace(fmt.Sprintf("%s (%s)", desc, id)),
				HTTPCode:    httpCode,
				RawResponse: string(body),
			}
		}
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return &FivePostError{
			Message:     fmt.Sprintf("decode response for %s: %v", path, err),
			HTTPCode:    httpCode,
			RawResponse: string(body),
		}
	}
	return nil
}

type BinaryFile struct {
	ContentType string
	FileName    string
	Data        []byte
}
