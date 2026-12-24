//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what kindOf — <table>.md는 자원, <feature>/<Name>.md는 흐름, .md 아님·더 깊음은 배치 밖
package tangdown

import "testing"

func TestKindOf(t *testing.T) {
	cases := []struct {
		rel  string
		kind Kind
		ok   bool
	}{
		{"things.md", KindResource, true},
		{"feat/Op.md", KindFlow, true},
		{"a/b/c.md", KindResource, true}, {"a/b/C.md", KindFlow, true}, {"Run.md", KindFlow, true}, {"../Out.md", "", false},
		{"notes.txt", "", false},
		{"feat/Op", "", false},
	}
	for _, c := range cases {
		kind, ok := kindOf(c.rel)
		if kind != c.kind || ok != c.ok {
			t.Errorf("kindOf(%q) = %q, %v; want %q, %v", c.rel, kind, ok, c.kind, c.ok)
		}
	}
}
