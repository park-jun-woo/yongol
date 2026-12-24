//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what sortDiagnostics — 파일·줄·열·코드 순 안정 정렬, 붙어 있게 된 똑같은 진단만 하나로
package hurl

import (
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSortDiagnostics(t *testing.T) {
	d := func(file string, line, col int, code, msg string) diagnostic.Diagnostic {
		return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: file, Line: line, Col: col}, Code: code, Level: diagnostic.LevelCheck, Message: msg}
	}
	b21 := d("b.hurl", 2, 1, CodeIgnoredInput, "x")
	a31 := d("a.hurl", 3, 1, CodeIgnoredInput, "x")
	a19 := d("a.hurl", 1, 9, CodeIgnoredInput, "x")
	a12s := d("a.hurl", 1, 2, CodeSyntax, "x")
	a12i := d("a.hurl", 1, 2, CodeIgnoredInput, "x")
	a12iy := d("a.hurl", 1, 2, CodeIgnoredInput, "y")
	cases := []struct {
		name string
		in   []diagnostic.Diagnostic
		want []diagnostic.Diagnostic
	}{
		{"nil", nil, nil},
		{"one", []diagnostic.Diagnostic{b21}, []diagnostic.Diagnostic{b21}},
		{"file, line, column, code", []diagnostic.Diagnostic{b21, a31, a19, a12s, a12i}, []diagnostic.Diagnostic{a12s, a12i, a19, a31, b21}},
		{"line before column", []diagnostic.Diagnostic{d("a.hurl", 1, 10, "C", "x"), d("a.hurl", 2, 1, "C", "x")}, []diagnostic.Diagnostic{d("a.hurl", 1, 10, "C", "x"), d("a.hurl", 2, 1, "C", "x")}},
		{"repeat dropped", []diagnostic.Diagnostic{a31, a12i, a31}, []diagnostic.Diagnostic{a12i, a31}},
		{"equal keys keep order", []diagnostic.Diagnostic{a12iy, a12i}, []diagnostic.Diagnostic{a12iy, a12i}},
		{"separated repeat kept", []diagnostic.Diagnostic{a12i, a12iy, a12i}, []diagnostic.Diagnostic{a12i, a12iy, a12i}},
		{"level differs", []diagnostic.Diagnostic{a12i, {Pos: a12i.Pos, Code: a12i.Code, Level: diagnostic.LevelLint, Message: "x"}}, []diagnostic.Diagnostic{a12i, {Pos: a12i.Pos, Code: a12i.Code, Level: diagnostic.LevelLint, Message: "x"}}},
	}
	for _, c := range cases {
		if got := sortDiagnostics(slices.Clone(c.in)); !slices.EqualFunc(got, c.want, diagnostic.Equal) {
			t.Errorf("%s: sortDiagnostics = %v, want %v", c.name, got, c.want)
		}
	}
}
