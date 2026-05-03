package fivepost

import (
	"errors"
	"fmt"
)

type FivePostError struct {
	Message     string
	HTTPCode    int
	RawResponse string
}

func (e *FivePostError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("fivepost: %s (http=%d)", e.Message, e.HTTPCode)
}

func AsFivePostError(err error) (*FivePostError, bool) {
	var fp *FivePostError
	if errors.As(err, &fp) {
		return fp, true
	}
	return nil, false
}
