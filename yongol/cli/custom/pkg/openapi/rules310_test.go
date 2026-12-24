//ff:func feature=openapi type=test control=sequence
//ff:what rules310 — 3.1.0 세트가 스펙 검증(OAV-001)과 확장 검사(OAV-002)를 함께 돌린다
package openapi

import (
	"reflect"
	"testing"
)

func TestRules310(t *testing.T) {
	src := "openapi: 3.1.0\ninfo: {title: t, version: \"1\", x-yongol-x: 1}\npaths: {}\ncomponents:\n  schemas:\n    A: {type: strin}\n"
	doc, _ := Parse("api.yaml", []byte(src))
	tt := doc.T
	if got, want := diagLines(orderDiagnostics(runRules(rules310(), "api.yaml", tt))), []string{"2:32 OAV-002", "6:9 OAV-001"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
