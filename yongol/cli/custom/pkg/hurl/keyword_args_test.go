//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what keywordArgs — 키워드 뒤 인자들(공백 하나 이상 뒤), cookie 경로, 공백·인자 오류와 무시된 입력 진단
package hurl

import (
	"testing"
)

func TestKeywordArgs(t *testing.T) {
	cookie := keywordSpec{name: "cookie"}
	status := keywordSpec{name: "status"}
	replace := keywordSpec{name: "replace", args: []parseFn[Value]{regexValue, quotedValueStrict}}
	cases := []struct {
		spec    keywordSpec
		in      string
		want    string
		err     string
		idx     int
		ignored int
	}{
		{status, " rest", "", "", 0, 0},
		{replace, ` /a/  "b"`, "regex:a@1:2 string:b@1:7", "", 9, 0},
		{replace, `/a/ "b"`, "", "1:1 fatal Parsing space: expecting a space", 0, 0},
		{replace, ` /a/"b"`, "", "1:5 fatal Parsing space: expecting a space", 4, 0},
		{replace, ` 1 "b"`, "", "1:2 fatal Parsing literal: expecting '\" or /'", 1, 0},
		{cookie, "\t\"sid\"", "string:sid@1:3", "", 6, 0},
		{cookie, ` "sid[Domain] x"`, "string:sid@1:3 string:Domain@1:7", "", 16, 1},
		{cookie, `"sid"`, "", "1:1 fatal Parsing space: expecting a space", 0, 0},
		{cookie, ` "sid[Bad]"`, "", "1:7 fatal Parsing cookie attribute: the cookie attribute is not valid", 11, 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		args, err := keywordArgs(r, c.spec)
		got := g8Values(args)
		if got != c.want || describeError(err) != c.err || r.idx != c.idx || len(*r.ignored) != c.ignored {
			t.Errorf("keywordArgs(%s, %q) = %q, %q, idx %d, %d ignored; want %q, %q, idx %d, %d ignored", c.spec.name, c.in, got, describeError(err), r.idx, len(*r.ignored), c.want, c.err, c.idx, c.ignored)
		}
	}
}
