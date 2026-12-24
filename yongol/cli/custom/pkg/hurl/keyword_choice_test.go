//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what keywordChoice — 키워드 표 차례 시도(접두 일치, 회복 가능한 인자 실패면 다음 키워드, 회복 불가는 바로, 마지막 실패 반환)
package hurl

import (
	"fmt"
	"testing"
)

func TestKeywordChoice(t *testing.T) {
	specs := []keywordSpec{
		{name: "decode", args: []parseFn[Value]{quotedValue}},
		{name: "dec"},
		{name: "split", args: []parseFn[Value]{quotedValueStrict}},
		{name: "toInt"},
	}
	cases := []struct {
		specs []keywordSpec
		in    string
		want  string
		err   string
		idx   int
	}{
		{specs, `decode "hex"`, "decode [string:hex@1:8]", "", 12},
		{specs, "decode 1", "dec []", "", 3},
		{specs, "toInt", "toInt []", "", 5},
		{specs, `split 1`, "split []", "1:7 fatal Parsing literal: expecting '\"'", 6},
		{specs, "count", " []", "1:1 recoverable Parsing literal: expecting 'toInt'", 0},
		{specs[:1], "decode 1", " []", "1:8 recoverable Parsing literal: expecting '\"'", 7},
		{nil, "x", " []", "", 0},
	}
	for _, c := range cases {
		r := testReader(c.in)
		name, args, err := keywordChoice(r, c.specs)
		got := fmt.Sprintf("%s [%s]", name, g8Values(args))
		if got != c.want || describeError(err) != c.err || r.idx != c.idx {
			t.Errorf("keywordChoice(%q) = %q, %q, idx %d; want %q, %q, idx %d", c.in, got, describeError(err), r.idx, c.want, c.err, c.idx)
		}
	}
}
