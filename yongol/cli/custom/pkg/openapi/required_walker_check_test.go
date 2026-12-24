//ff:func feature=openapi type=test control=sequence
//ff:what requiredWalker.check — 없는 이름마다 하나, 항목 위치가 없으면 스키마 키(그것도 없으면 파일), 이름 집합이 비면 건너뜀
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestRequiredWalkerCheck(t *testing.T) {
	w := &requiredWalker{path: "a.yaml"}
	s := &openapi3.Schema{Required: []string{"a", "b", "c"}}
	w.check(s, map[string]bool{})
	if len(w.diags) != 0 {
		t.Fatalf("no names: %v", w.diags)
	}
	w.check(s, map[string]bool{"b": true})
	if len(w.diags) != 2 || w.diags[0].File != "a.yaml" || w.diags[0].Message != `required names "a", but the schema declares no property "a"` {
		t.Errorf("got %v", w.diags)
	}
}
