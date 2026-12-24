//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what pointerStep — 매핑은 (키, 값), 시퀀스는 항목 두 번, 범위 밖·숫자 아님·스칼라는 (nil, nil)
package openapi

import "testing"

func TestPointerStep(t *testing.T) {
	m := yamlRoot([]byte("a: 1\n"))
	if k, v := pointerStep(m, "a"); k == nil || k.Value != "a" || v.Value != "1" {
		t.Errorf("mapping: %v %v", k, v)
	}
	s := yamlRoot([]byte("[p, q]\n"))
	if k, v := pointerStep(s, "1"); k == nil || k != v || k.Value != "q" {
		t.Errorf("sequence: %v %v", k, v)
	}
	for _, seg := range []string{"x", "-1", "2"} {
		if k, v := pointerStep(s, seg); k != nil || v != nil {
			t.Errorf("sequence %q must miss", seg)
		}
	}
	if k, v := pointerStep(yamlRoot([]byte("x\n")), "a"); k != nil || v != nil {
		t.Error("scalar must miss")
	}
}
