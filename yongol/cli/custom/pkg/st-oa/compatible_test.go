//ff:func feature=stoa type=test control=iteration dimension=1
//ff:what compatible — URL 변환, 미확정 형, 배열과 중첩 예외의 판정
package stoa

import "testing"

func TestCompatible(t *testing.T) {
	url := &vtype{Kinds: []string{"string"}, URL: true}
	integer := &vtype{Kinds: []string{"integer"}}
	number := &vtype{Kinds: []string{"number"}}
	null := &vtype{Null: true}
	array := func(t *vtype) *vtype { return &vtype{Kinds: []string{"array"}, Item: t} }
	fetch := use{Attr: "data-fetch"}
	get := &operation{Method: "GET"}
	for _, tt := range []struct {
		name       string
		have, want *vtype
		param      bool
		op         *operation
		fits       bool
	}{
		{"URL parameter", url, integer, true, get, true},
		{"URL number", url, number, true, get, true},
		{"URL boolean union", url, &vtype{Kinds: []string{"object", "boolean"}}, true, get, true},
		{"URL object", url, &vtype{Kinds: []string{"object"}}, true, get, false},
		{"integer widening", integer, number, false, get, true},
		{"URL body", url, integer, false, get, false},
		{"method mismatch belongs to STOAV011", url, integer, false, &operation{Method: "POST"}, true},
		{"unknown source", nil, integer, false, nil, true},
		{"unknown target", integer, nil, false, nil, true},
		{"null denied", null, integer, false, nil, false},
		{"nullable", null, &vtype{Kinds: []string{"integer"}, Nullable: true}, false, nil, true},
		{"array widening", array(integer), array(number), false, nil, true},
		{"array narrowing", array(number), array(integer), false, nil, false},
	} {
		if got := compatible(tt.have, tt.want, tt.param, fetch, tt.op); got != tt.fits {
			t.Errorf("%s: %t", tt.name, got)
		}
	}
}
