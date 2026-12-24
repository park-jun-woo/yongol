//ff:func feature=ftoa type=test control=sequence
//ff:what fieldPos — 적힌 필드 위치, 없으면 메서드 키 위치, Origin이 없으면 빈 Pos
package ftoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFieldPos(t *testing.T) {
	op := &openapi3.Operation{Origin: &openapi3.Origin{
		Key:    &openapi3.Location{File: "a.yaml", Line: 7, Column: 5},
		Fields: openapi3.FieldLocations{{File: "a.yaml", Line: 8, Column: 7, Name: "operationId"}},
	}}
	if got := fieldPos(op, "operationId"); got != (diagnostic.Pos{File: "a.yaml", Line: 8, Col: 7}) {
		t.Errorf("field: %+v", got)
	}
	if got := fieldPos(op, "security"); got != (diagnostic.Pos{File: "a.yaml", Line: 7, Col: 5}) {
		t.Errorf("key: %+v", got)
	}
	if got := fieldPos(&openapi3.Operation{}, "security"); got != (diagnostic.Pos{}) {
		t.Errorf("no origin: %+v", got)
	}
}
