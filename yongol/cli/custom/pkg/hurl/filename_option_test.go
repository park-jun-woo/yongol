//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what filenameOption — 파일 이름 옵션 값을 문자열 Value로(\: 는 오류, 빈 값은 "expecting a filename")
package hurl

import "testing"

func TestFilenameOption(t *testing.T) {
	cases := []struct {
		in, want, err string
		idx           int
	}{
		{"certs/{{env}}.pem # c", `1:1 string "certs/{{env}}.pem"/3`, "", 17},
		{"out\\ file.bin", `1:1 string "out file.bin"/1`, "", 13},
		{"a\\:b", `0:0  ""`, "1:3 fatal Parsing escape character: the escaping sequence is not valid", 3},
		{"", `0:0  ""`, "1:1 fatal Parsing filename: expecting a filename", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		v, err := filenameOption(r)
		if got, gotErr := g7ShowValue(v), describeError(err); got != c.want || gotErr != c.err || r.idx != c.idx {
			t.Errorf("filenameOption(%q) = %s, %q, idx %d; want %s, %q, idx %d", c.in, got, gotErr, r.idx, c.want, c.err, c.idx)
		}
	}
}
