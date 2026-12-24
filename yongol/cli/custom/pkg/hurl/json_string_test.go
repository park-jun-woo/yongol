//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonString — 문자열 값(이스케이프·자리표시자, 위치)을 JSONString으로, 따옴표 없음은 회복 가능, 잘못된 이스케이프는 회복 불가
package hurl

import "testing"

func TestJSONString(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: `"a{{x}}"`, want: `string:"a{{x}}"@1:1`, wantIdx: 8},
		{in: `"tab\there",`, want: `string:"tab\there"@1:1`, wantIdx: 11},
		{in: "[\n  \"\"]", skip: 4, want: `string:""@2:3`, wantIdx: 6},
		{in: "x", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '\"'"},
		{in: `"\q"`, want: ":@0:0", wantIdx: 3, wantErr: "1:3 fatal Parsing escape character: the escaping sequence is not valid"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		v, err := jsonString(r)
		if got := g4DescribeJSON(v); got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonString(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
