//ff:func feature=openapi type=test control=sequence
//ff:what flattenErrors — nil은 없음, 낱개는 그대로, 중첩 MultiError·errors.Join은 편다, 문구를 더하는 다중 %w는 통째, 감싼 MultiError는 문맥 붙여 편다
package openapi

import (
	"errors"
	"fmt"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestFlattenErrors(t *testing.T) {
	if got := flattenErrors(nil); got != nil {
		t.Errorf("nil: %v", got)
	}
	a, b, c := errors.New("a"), errors.New("b"), errors.New("c")
	if got := flattenErrors(a); len(got) != 1 || got[0] != a {
		t.Errorf("single: %v", got)
	}
	got := flattenErrors(openapi3.MultiError{a, openapi3.MultiError{b, c}})
	if len(got) != 3 || got[0] != a || got[1] != b || got[2] != c {
		t.Errorf("nested: %v", got)
	}
	got = flattenErrors(errors.Join(a, openapi3.MultiError{b, c}))
	if len(got) != 3 || got[0] != a || got[1] != b || got[2] != c {
		t.Errorf("join: %v", got)
	}
	two := fmt.Errorf("json error: %w, yaml error: %w", a, b)
	if got := flattenErrors(two); len(got) != 1 || got[0] != two {
		t.Errorf("multi %%w: %v", got)
	}
	got = flattenErrors(&openapi3.SectionValidationError{Section: "paths", Cause: openapi3.MultiError{a, b}})
	if len(got) != 2 || got[0].Error() != "invalid paths: a" || got[1].Error() != "invalid paths: b" || !errors.Is(got[1], b) {
		t.Errorf("wrapped: %v", got)
	}
}
