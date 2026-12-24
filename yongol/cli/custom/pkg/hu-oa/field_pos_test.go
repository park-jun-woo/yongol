//ff:func feature=huoa type=test control=sequence
//ff:what fieldPos — 필드가 있으면 그 위치, 없으면 메서드 키 위치, 원본 기록이 없으면 0
package huoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFieldPos(t *testing.T) {
	get := testOps(t)[3].Op
	if p := fieldPos(get, "operationId"); p.File != "api/openapi.yaml" || p.Line != 38 || p.Col != 7 {
		t.Fatalf("field: %+v", p)
	}
	if p := fieldPos(get, "security"); p.Line != 37 || p.Col != 5 {
		t.Fatalf("method key: %+v", p)
	}
	if p := fieldPos(&openapi3.Operation{}, "operationId"); p != (diagnostic.Pos{}) {
		t.Fatalf("no origin: %+v", p)
	}
}
