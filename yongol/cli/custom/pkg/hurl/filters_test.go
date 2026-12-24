//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what filters — 공백으로 나뉜 필터들, 공백 뒤가 필터가 아니면 공백 앞으로 되돌아감, 인자 오류는 회복 불가
package hurl

import "testing"

func TestFilters(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  string
		idx  int
	}{
		{"", "", "", 0},
		{"== 1", "", "", 0},
		{" count", "count@1:2()", "", 6},
		{" count\ttoInt  == 1", "count@1:2() toInt@1:8()", "", 12},
		{` nth 0 split ","`, "nth@1:2(integer:0@1:6) split@1:8(string:,@1:14)", "", 16},
		{"  ", "", "", 0},
		{` count split 1`, "", "1:14 fatal Parsing literal: expecting '\"'", 13},
	}
	for _, c := range cases {
		r := testReader(c.in)
		fs, err := filters(r)
		got := g8Filters(fs)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("filters(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
