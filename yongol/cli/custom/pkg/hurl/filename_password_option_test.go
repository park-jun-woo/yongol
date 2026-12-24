//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what filenamePasswordOption — cert 옵션 값(파일:암호, \: 는 그대로 남김)을 문자열 Value로, 빈 값·"["로 시작은 오류
package hurl

import "testing"

func TestFilenamePasswordOption(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"client.pem:secret", `1:1 string "client.pem:secret"/1`, "", 17},
		{"file\\:123:pwd\\:\\#:", `1:1 string "file\\:123:pwd\\:#:"/1`, "", 18},
		{"{{cert}}:{{pw}} # c", `1:1 string "{{cert}}:{{pw}}"/3`, "", 15},
		{"", `0:0  ""`, "1:1 fatal Parsing filename: expecting a filename", 0},
		{"[x]", `0:0  ""`, "1:1 fatal Parsing literal: expecting 'filename'", 3},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := filenamePasswordOption(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("filenamePasswordOption(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
