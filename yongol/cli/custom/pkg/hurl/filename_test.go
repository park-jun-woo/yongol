//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what filename — 파일 이름(글·이스케이프·자리표시자, 암호 꼴 \:), 빈 이름·"["로 시작·잘못된 자리표시자·이스케이프 오류
package hurl

import (
	"fmt"
	"testing"
)

func TestFilename(t *testing.T) {
	cases := []struct {
		in       string
		password bool
		want     string
		err      string
		idx      int
	}{
		{"a.pem rest", false, `1:1 "a.pem"/1`, "", 5},
		{"dir/{{name}}.pem", false, `1:1 "dir/{{name}}.pem"/3`, "", 16},
		{"{{a}}{{b}}", false, `1:1 "{{a}}{{b}}"/2`, "", 10},
		{"my\\ file\\#1;x", false, `1:1 "my file#1"/1`, "", 11},
		{"{{x}}[a]", false, `1:1 "{{x}}[a]"/2`, "", 8},
		{"file\\:pw:x", true, `1:1 "file\\:pw:x"/1`, "", 10},
		{"", false, `0:0 ""/0`, "1:1 fatal Parsing filename: expecting a filename", 0},
		{"# comment", false, `0:0 ""/0`, "1:1 fatal Parsing filename: expecting a filename", 0},
		{"[a].pem", false, `0:0 ""/0`, "1:1 fatal Parsing literal: expecting 'filename'", 7},
		{"{{ }}", false, `0:0 ""/0`, "1:4 fatal Parsing template variable: expecting a variable", 3},
		{"file\\:pw", false, `0:0 ""/0`, "1:6 fatal Parsing escape character: the escaping sequence is not valid", 6},
	}
	for _, c := range cases {
		r := testReader(c.in)
		tpl, err := filename(r, c.password)
		got := fmt.Sprintf("%d:%d %q/%d", tpl.Line, tpl.Col, tpl.String(), len(tpl.Parts))
		if gotErr := describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("filename(%q, %t) = %s, %q, idx %d; want %s, %q, idx %d", c.in, c.password, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
