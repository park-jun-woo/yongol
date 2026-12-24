//ff:func feature=openapi type=test control=sequence
//ff:what runRules — 규칙을 순서대로 돌려 진단을 이어 붙인다(규칙이 없으면 nil)
package openapi

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRunRules(t *testing.T) {
	mk := func(code string) rule {
		return rule{name: code, check: func(path string, _ *openapi3.T) []diagnostic.Diagnostic {
			return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Code: code}}
		}}
	}
	ds := runRules([]rule{mk("B"), mk("A")}, "p", &openapi3.T{})
	if len(ds) != 2 || ds[0].Code != "B" || ds[1].Code != "A" || ds[0].File != "p" {
		t.Errorf("got %v", ds)
	}
	if ds := runRules(nil, "p", nil); ds != nil {
		t.Errorf("no rules: %v", ds)
	}
}
