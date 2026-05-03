package fivepost

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestClient_JWTAndGetPvzList(t *testing.T) {
	t.Parallel()

	token := mustJWT(t, time.Now().Add(2*time.Hour).Unix())
	var sawAuth bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "jwt-generate-claims"):
			if r.Method != http.MethodPost {
				t.Fatalf("jwt method=%s", r.Method)
			}
			_ = r.ParseForm()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"jwt": token})
		case strings.Contains(r.URL.Path, "pickuppoints/query"):
			if ah := r.Header.Get("Authorization"); !strings.HasPrefix(ah, "Bearer ") {
				t.Fatalf("missing bearer: %q", ah)
			}
			sawAuth = true
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"content":[],"totalPages":0}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)

	cl, err := NewClient("test-api-key", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	cl.HTTPClient = srv.Client()

	ctx := context.Background()
	var out map[string]any
	if err := cl.GetPvzList(ctx, 0, 5, &out); err != nil {
		t.Fatal(err)
	}
	if !sawAuth {
		t.Fatal("expected authorized pickuppoints call")
	}
}

func TestHandleResponse_Fault(t *testing.T) {
	t.Parallel()

	body := []byte(`{"fault":{"faultstring":"boom"}}`)
	err := handleResponse(400, "application/json", body, "/x", "{}", nil)
	fp, ok := AsFivePostError(err)
	if !ok || fp.Message != "boom" || fp.HTTPCode != 400 {
		t.Fatalf("unexpected: %v ok=%v", err, ok)
	}
}

func TestCalculationTariff_Parity(t *testing.T) {
	t.Parallel()

	cl, err := NewClient("k")
	if err != nil {
		t.Fatal(err)
	}
	res, err := cl.CalculationTariff("1", 1000, 0, "PREPAYMENT", false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Price != 187 || res.DeliveryDays != 3 {
		t.Fatalf("got %+v", res)
	}
}

func mustJWT(t *testing.T, exp int64) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": exp,
	})
	s, err := tok.SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}
