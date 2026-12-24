//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what jsonPlaceholder — {{변수}}·{{함수}}를 JSON 값으로(값 위치와 식 위치), "{{" 없음은 회복 가능, 빈 식·"}}" 없음은 회복 불가
package hurl

import (
	"fmt"
	"testing"
)

func TestJSONPlaceholder(t *testing.T) {
	cases := []struct {
		in      string
		skip    int
		want    string
		wantIdx int
		wantErr string
	}{
		{in: "{{x}}", want: "placeholder:{{x}}@1:1 expr x@1:3 function=false", wantIdx: 5},
		{in: "{{ newDate }},", want: "placeholder:{{newDate}}@1:1 expr newDate@1:4 function=true", wantIdx: 13},
		{in: "[\n {{a-b_1}}]", skip: 3, want: "placeholder:{{a-b_1}}@2:2 expr a-b_1@2:4 function=false", wantIdx: 12},
		{in: "x", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '{{'"},
		{in: "{x}", want: ":@0:0", wantIdx: 0, wantErr: "1:1 recoverable Parsing literal: expecting '{{'"},
		{in: "{{}}", want: ":@0:0", wantIdx: 2, wantErr: "1:3 fatal Parsing template variable: expecting a variable"},
		{in: "{{x}", want: ":@0:0", wantIdx: 4, wantErr: "1:4 fatal Parsing literal: expecting '}}'"},
	}
	for _, c := range cases {
		r := testReader(c.in)
		r.idx = c.skip
		v, err := jsonPlaceholder(r)
		got := g4DescribeJSON(v)
		if p := v.Placeholder; p != nil {
			got += fmt.Sprintf(" expr %s@%d:%d function=%v", p.Name, p.Line, p.Col, p.Function)
		}
		if got != c.want || r.idx != c.wantIdx || describeError(err) != c.wantErr {
			t.Errorf("jsonPlaceholder(%q) = %s, idx %d, err %q; want %s, idx %d, err %q",
				c.in, got, r.idx, describeError(err), c.want, c.wantIdx, c.wantErr)
		}
	}
}
