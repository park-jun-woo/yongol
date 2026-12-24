//ff:func feature=openapi type=test control=sequence
//ff:what contextError.Unwrap — 감싼 항목 오류를 준다
package openapi

import (
	"errors"
	"testing"
)

func TestContextErrorUnwrap(t *testing.T) {
	a := errors.New("a")
	if got := (&contextError{msg: "x: a", err: a}).Unwrap(); got != a {
		t.Errorf("got %v", got)
	}
}
