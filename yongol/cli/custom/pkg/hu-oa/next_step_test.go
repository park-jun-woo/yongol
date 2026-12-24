//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what nextStep — "."·"[" 단계를 읽고 ".."·".*"·다른 글자는 거짓
package huoa

import "testing"

func TestNextStep(t *testing.T) {
	if s, rest, ok := nextStep(".a.b"); !ok || s.Name != "a" || rest != ".b" {
		t.Fatalf("dot: %+v %q %v", s, rest, ok)
	}
	if s, rest, ok := nextStep("[2].b"); !ok || !s.Index || rest != ".b" {
		t.Fatalf("bracket: %+v %q %v", s, rest, ok)
	}
	for _, r := range []string{"..a", ".*", "a"} {
		if _, _, ok := nextStep(r); ok {
			t.Errorf("%s: step", r)
		}
	}
}
