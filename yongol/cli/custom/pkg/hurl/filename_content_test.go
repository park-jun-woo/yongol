//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what filenameContent — 이스케이프와 파일 이름 글자를 이어 읽은 글(빈 글, 멈춤 글자, 암호 꼴 \:, 이스케이프 오류)
package hurl

import "testing"

func TestFilenameContent(t *testing.T) {
	cases := []struct {
		in       string
		password bool
		want     string
		err      string
		idx      int
	}{
		{"", false, "", "", 0},
		{"{{x}}", false, "", "", 0},
		{"a.pem b", false, "a.pem", "", 5},
		{"\\#x\\ y;z", false, "#x y", "", 6},
		{"\\u{41}B{", false, "AB", "", 7},
		{"a\\:b", true, "a\\:b", "", 4},
		{"a\\:b", false, "", "1:3 fatal Parsing escape character: the escaping sequence is not valid", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		got, err := filenameContent(r, c.password)
		if gotErr := describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("filenameContent(%q, %t) = %q, %q, idx %d; want %q, %q, idx %d", c.in, c.password, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
