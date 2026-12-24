//ff:func feature=openapi type=test control=sequence
//ff:what flattenAll — 빈 목록은 없음, 항목마다 펴서 차례로 잇는다
package openapi

import (
	"errors"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestFlattenAll(t *testing.T) {
	if got := flattenAll(nil); got != nil {
		t.Errorf("empty: %v", got)
	}
	a, b, c := errors.New("a"), errors.New("b"), errors.New("c")
	got := flattenAll([]error{a, openapi3.MultiError{b, c}})
	if len(got) != 3 || got[0] != a || got[1] != b || got[2] != c {
		t.Errorf("got %v", got)
	}
}
