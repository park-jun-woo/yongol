//ff:func feature=openapi type=test control=sequence
//ff:what flattenWrapped — 감싼 게 없거나 하나면 통째, 원인 문구가 없으면 통째, 다중 오류를 감쌌으면 항목마다 바깥 문구를 살린다
package openapi

import (
	"errors"
	"fmt"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestFlattenWrapped(t *testing.T) {
	a, b := errors.New("a"), errors.New("b")
	if got := flattenWrapped(a); len(got) != 1 || got[0] != a {
		t.Errorf("plain: %v", got)
	}
	one := fmt.Errorf("x: %w", a)
	if got := flattenWrapped(one); len(got) != 1 || got[0] != one {
		t.Errorf("one cause: %v", got)
	}
	or := &contextError{msg: "a Or b", err: openapi3.MultiError{a, b}} // the text does not contain "a | b"
	if got := flattenWrapped(or); len(got) != 1 || got[0] != or {
		t.Errorf("or: %v", got)
	}
	got := flattenWrapped(fmt.Errorf("x: %w (at y)", openapi3.MultiError{a, b}))
	if len(got) != 2 || got[0].Error() != "x: a (at y)" || got[1].Error() != "x: b (at y)" || errors.Unwrap(got[0]) != a {
		t.Errorf("wrapped: %v", got)
	}
}
