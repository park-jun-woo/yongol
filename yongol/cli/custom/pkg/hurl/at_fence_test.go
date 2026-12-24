//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what atFence — 글 끝, "```" 앞, "``"·다른 글자 앞을 가리고 커서를 옮기지 않는지
package hurl

import "testing"

func TestAtFence(t *testing.T) {
	cases := []struct {
		in   string
		skip int
		want bool
	}{
		{"", 0, true},
		{"```", 0, true},
		{"```json", 0, true},
		{"``", 0, false},
		{"a```", 0, false},
		{"a```", 1, true},
		{"ab", 2, true},
		{"`` `", 0, false},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		if got := atFence(r); got != c.want || r.idx != c.skip {
			t.Errorf("atFence(%q at %d) = %v, cursor %d; want %v, cursor %d", c.in, c.skip, got, r.idx, c.want, c.skip)
		}
	}
}
