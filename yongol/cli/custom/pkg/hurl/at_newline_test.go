//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what atNewline — "\n"·"\r\n" 앞이면 참, 홀로 선 "\r"·다른 글자·끝이면 거짓, 커서는 그대로
package hurl

import "testing"

func TestAtNewline(t *testing.T) {
	cases := []struct {
		in   string
		skip int
		want bool
	}{
		{in: "\n", want: true},
		{in: "\nx", want: true},
		{in: "\r\n", want: true},
		{in: "\r", want: false},
		{in: "\rx", want: false},
		{in: "", want: false},
		{in: "a\n", want: false},
		{in: "a\n", skip: 1, want: true},
		{in: "a\n", skip: 2, want: false},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		if got := atNewline(r); got != c.want || r.idx != c.skip {
			t.Errorf("atNewline(%q at %d) = %v, idx %d; want %v, idx %d", c.in, c.skip, got, r.idx, c.want, c.skip)
		}
	}
}
