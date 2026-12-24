//ff:func feature=style type=test control=sequence
//ff:what Parse — 같은 입력을 두 번 읽으면 같은 시트·진단을 내고, 진단은 위치순으로 정렬되는지 본다
package style

import (
	"reflect"
	"testing"
)

func TestParseDeterministic(t *testing.T) {
	// The NUL on line 5 is found by the token check before the grammar
	// reports line 1; the result is still sorted by position.
	src := []byte(".x {}\n@theme {\n  --color-a: red;\n  color: blue;\n  --color-b: r\x00d;\n}\n@layer components {\n  .a.b { @apply p-4; }\n  .c { @apply m-2; }\n}\n@media x {}\n")
	s1, d1 := Parse("a/style.css", src)
	s2, d2 := Parse("a/style.css", src)
	expectDiags(t, d1, "CSP-003 1:1", "CSP-005 4:3", "CSP-002 5:15", "CSP-006 8:3", "CSP-003 11:1")
	if !reflect.DeepEqual(d1, d2) {
		t.Errorf("diagnostics differ:\n%v\n%v", d1, d2)
	}
	if !reflect.DeepEqual(s1, s2) {
		t.Errorf("sheets differ:\n%+v\n%+v", s1, s2)
	}
	if d1[0].File != "a/style.css" || len(s1.Tokens) != 2 || len(s1.Components) != 1 {
		t.Errorf("file %q, %d tokens, %d components", d1[0].File, len(s1.Tokens), len(s1.Components))
	}
}
