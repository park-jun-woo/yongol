//ff:func feature=openapi type=test control=sequence
//ff:what errorPos — Origin 없으면 파일만, 가장 안쪽 Origin의 키, 오류가 이름 댄 필드가 있으면 그 필드
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestErrorPos(t *testing.T) {
	if got := errorPos("f", &openapi3.SectionValidationError{Section: "info", Cause: &openapi3.ValidationError{Message: "x"}}); got != (diagnostic.Pos{File: "f"}) {
		t.Errorf("no origin: %+v", got)
	}
	outer := &openapi3.Origin{Key: &openapi3.Location{File: "f", Line: 2, Column: 1}}
	inner := &openapi3.Origin{
		Key:    &openapi3.Location{File: "f", Line: 7, Column: 5},
		Fields: openapi3.FieldLocations{{File: "f", Line: 9, Column: 7, Name: "operationID"}},
	}
	err := &openapi3.RequiredFieldError{Field: "info.version", Origin: outer, Cause: &openapi3.ExtraSiblingFieldsError{Fields: []string{"operationID"}, Origin: inner}}
	if got := errorPos("f", err); got != (diagnostic.Pos{File: "f", Line: 9, Col: 7}) {
		t.Errorf("field: %+v", got)
	}
	err = &openapi3.RequiredFieldError{Field: "info.version", Origin: outer, Cause: &openapi3.ValidationError{Message: "x"}}
	if got := errorPos("f", err); got != (diagnostic.Pos{File: "f", Line: 2, Col: 1}) {
		t.Errorf("key: %+v", got)
	}
}
