//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what filenameEscapedChar — 파일 이름 이스케이프 하나(글자 이스케이프, 제어 문자, \u{..}, 암호 꼴 \:, 잘못된 이스케이프, 역슬래시 없음)
package hurl

import "testing"

func TestFilenameEscapedChar(t *testing.T) {
	cases := []struct {
		in       string
		password bool
		want     string
		err      string
		idx      int
	}{
		{"x", false, "", "1:1 recoverable Parsing literal: expecting '\\'", 0},
		{"\\\\", false, "\\", "", 2},
		{"\\#", false, "#", "", 2},
		{"\\;", false, ";", "", 2},
		{"\\ ", false, " ", "", 2},
		{"\\{", false, "{", "", 2},
		{"\\}", false, "}", "", 2},
		{"\\:", true, "\\:", "", 2},
		{"\\:", false, "", "1:2 fatal Parsing escape character: the escaping sequence is not valid", 2},
		{"\\u{e9}", false, "é", "", 6},
		{"\\u{110000}", false, "\x00", "1:10 fatal Parsing unicode literal: Invalid unicode literal", 9},
		{"\\u41", false, "\x00", "1:3 fatal Parsing literal: expecting '{'", 3},
		{"\\b", false, "\b", "", 2},
		{"\\f", false, "\f", "", 2},
		{"\\n", false, "\n", "", 2},
		{"\\r", false, "\r", "", 2},
		{"\\t", false, "\t", "", 2},
		{"\\q", true, "", "1:2 fatal Parsing escape character: the escaping sequence is not valid", 2},
		{"\\", false, "", "1:2 fatal Parsing escape character: the escaping sequence is not valid", 1},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := filenameEscapedChar(r, c.password)
		if gotErr := describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("filenameEscapedChar(%q, %t) = %q, %q, idx %d; want %q, %q, idx %d", c.in, c.password, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
