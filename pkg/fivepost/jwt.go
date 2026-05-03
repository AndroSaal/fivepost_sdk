package fivepost

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const jwtSkew = 90 * time.Second

func tokenExpiresAt(token string) (exp time.Time, ok bool, err error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return time.Time{}, false, fmt.Errorf("empty token")
	}
	p := jwt.NewParser()
	tok, _, err := p.ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return time.Time{}, false, err
	}
	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return time.Time{}, false, fmt.Errorf("unexpected claims type")
	}
	raw, present := claims["exp"]
	if !present {
		return time.Time{}, false, nil
	}
	switch v := raw.(type) {
	case float64:
		return time.Unix(int64(v), 0).UTC(), true, nil
	case int64:
		return time.Unix(v, 0).UTC(), true, nil
	default:
		return time.Time{}, false, fmt.Errorf("unsupported exp type %T", v)
	}
}

func tokenNeedsRefresh(token string, now time.Time) bool {
	exp, hasExp, err := tokenExpiresAt(token)
	if err != nil || !hasExp {
		return true
	}
	return !now.Add(jwtSkew).Before(exp)
}
