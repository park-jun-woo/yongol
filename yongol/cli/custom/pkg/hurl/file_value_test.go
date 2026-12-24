//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what fileValue — "file,이름;"(이름은 자리표시자 포함 템플릿, 앞뒤 공백 허용), file 없음은 회복 가능, ","·이름·";" 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestFileValue(t *testing.T) {
	cases := []struct {
		in   string
		want string
		idx  int
	}{
		{"file,a.txt; tail", "1:1 file \"a.txt\"@1:6", 11},
		{"file, {{dir}}/b.bin ;", "1:1 file \"{{dir}}/b.bin\"@1:7", 21},
		{"x", "1:1 recoverable Parsing literal: expecting 'file'", 0},
		{"file;", "1:5 fatal Parsing literal: expecting ','", 5},
		{"file,;", "1:6 fatal Parsing filename: expecting a filename", 5},
		{"file,{{ }};", "1:9 fatal Parsing template variable: expecting a variable", 8},
		{"file,a.txt", "1:11 fatal Parsing literal: expecting ';'", 10},
		{"file,a b;", "1:8 fatal Parsing literal: expecting ';'", 8},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := fileValue(r)
		got := describeError(err)
		if err == nil {
			got = fmt.Sprintf("%d:%d %s %q@%d:%d", v.Line, v.Col, v.Kind, v.Template.String(), v.Template.Line, v.Template.Col)
		}
		if got != c.want || r.idx != c.idx {
			t.Errorf("fileValue(%q) = %s (idx %d), want %s (idx %d)", c.in, got, r.idx, c.want, c.idx)
		}
	}
}
