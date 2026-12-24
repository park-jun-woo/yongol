//ff:func feature=huoa type=test control=sequence
//ff:what dotStep — "."·"[" 앞까지가 이름, 빈 이름은 거짓
package huoa

import "testing"

func TestDotStep(t *testing.T) {
	if s, rest, ok := dotStep("ab[0]"); !ok || s.Name != "ab" || rest != "[0]" {
		t.Fatalf("%+v %q %v", s, rest, ok)
	}
	if s, rest, ok := dotStep("ab"); !ok || s.Name != "ab" || rest != "" {
		t.Fatalf("end: %+v %q %v", s, rest, ok)
	}
	if _, _, ok := dotStep("[0]"); ok {
		t.Fatal("empty name")
	}
}
