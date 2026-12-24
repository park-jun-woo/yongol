//ff:func feature=huoa type=test control=iteration dimension=1
//ff:what bracketStep — 따옴표 이름과 음이 아닌 번호만 단계, 닫는 괄호 없음·*·?·:·,·음수는 거짓
package huoa

import "testing"

func TestBracketStep(t *testing.T) {
	if s, rest, ok := bracketStep("'a b'].c"); !ok || s.Name != "a b" || rest != ".c" {
		t.Fatalf("quoted: %+v %q %v", s, rest, ok)
	}
	if s, _, ok := bracketStep(`"x"]`); !ok || s.Name != "x" {
		t.Fatalf("double: %+v %v", s, ok)
	}
	if s, _, ok := bracketStep("10]"); !ok || !s.Index {
		t.Fatalf("index: %+v %v", s, ok)
	}
	for _, r := range []string{"0", "]", "*]", "?(@.a)]", "0:1]", "0,1]", "-1]", "'a]"} {
		if _, _, ok := bracketStep(r); ok {
			t.Errorf("%s: step", r)
		}
	}
}
