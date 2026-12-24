//ff:func feature=openapi type=test control=sequence
//ff:what specDiagnostics — 오류 없으면 없음, 낱개마다 위치 있는 OAV-001(검증 단계), 같은 곳의 같은 안쪽 오류는 문구 순 첫 것 하나, 다른 문구는 그 Basis에 한 번씩
package openapi

import (
	"errors"
	"slices"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSpecDiagnostics(t *testing.T) {
	if got := specDiagnostics("f", nil); got != nil {
		t.Errorf("nil: %v", got)
	}
	o := &openapi3.Origin{Key: &openapi3.Location{File: "f", Line: 3, Column: 5}}
	leaf := &openapi3.SchemaTypeError{Type: "strin", Origin: o}
	err := openapi3.MultiError{
		&openapi3.SectionValidationError{Section: "paths", Cause: leaf},
		errors.New("plain"),
		&openapi3.SectionValidationError{Section: "components", Cause: leaf},
		&openapi3.SectionValidationError{Section: "components", Cause: leaf}, // same text: nothing to keep
		&openapi3.SectionValidationError{Section: "paths", Cause: leaf},      // already in Basis
	}
	got := specDiagnostics("f", err)
	if len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	if got[0].Pos != (diagnostic.Pos{File: "f", Line: 3, Col: 5}) || got[0].Message != `invalid components: unsupported 'type' value "strin"` {
		t.Errorf("first: %+v", got[0])
	}
	if want := []string{`also reported as: invalid paths: unsupported 'type' value "strin"`}; !slices.Equal(got[0].Basis, want) {
		t.Errorf("first basis: %q", got[0].Basis)
	}
	if got[1].Pos != (diagnostic.Pos{File: "f"}) || got[1].Code != CodeSpec || got[1].Level != diagnostic.LevelCheck || got[1].Phase != diagnostic.PhaseValidate || got[1].Message != "plain" || got[1].Basis != nil {
		t.Errorf("second: %+v", got[1])
	}
}
