//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what compareDiagnostic — 파일, 줄, 열, 코드, 메시지 차례로 비교하고 모두 같으면 0
package openapi

import "testing"

func TestCompareDiagnostic(t *testing.T) {
	base := Diagnostic{Pos: Pos{File: "a", Line: 2, Col: 2}, Code: "B", Message: "m"}
	cases := []struct {
		name string
		b    Diagnostic
		want int
	}{
		{"file", Diagnostic{Pos: Pos{File: "b", Line: 1, Col: 1}, Code: "A", Message: "a"}, -1},
		{"line", Diagnostic{Pos: Pos{File: "a", Line: 1, Col: 9}, Code: "Z", Message: "z"}, 1},
		{"col", Diagnostic{Pos: Pos{File: "a", Line: 2, Col: 3}, Code: "A", Message: "a"}, -1},
		{"code", Diagnostic{Pos: Pos{File: "a", Line: 2, Col: 2}, Code: "A", Message: "z"}, 1},
		{"message", Diagnostic{Pos: Pos{File: "a", Line: 2, Col: 2}, Code: "B", Message: "z"}, -1},
		{"equal", base, 0},
	}
	for _, c := range cases {
		if got := compareDiagnostic(base, c.b); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
