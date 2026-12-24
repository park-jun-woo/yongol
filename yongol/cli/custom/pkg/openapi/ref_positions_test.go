//ff:func feature=openapi type=test control=sequence
//ff:what refPositions — YAML이 아니면 없음, 아니면 값이 ref인 "$ref" 키 위치를 원문 순으로
package openapi

import (
	"reflect"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRefPositions(t *testing.T) {
	if got := refPositions("f.yaml", []byte("a: [\n"), "x"); got != nil {
		t.Errorf("invalid yaml: %v", got)
	}
	src := []byte("a:\n  $ref: x\n  b:\n    $ref: y\n    c: {$ref: x}\n")
	got := refPositions("f.yaml", src, "x")
	want := []diagnostic.Pos{{File: "f.yaml", Line: 2, Col: 3}, {File: "f.yaml", Line: 5, Col: 9}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
