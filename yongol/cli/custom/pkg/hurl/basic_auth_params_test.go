//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what basicAuthParams — "사용자: 암호" 한 줄만 읽고, 없으면 빈 목록(커서 그대로), 값 오류는 회복 불가로 돌려준다
package hurl

import (
	"fmt"
	"testing"
)

func TestBasicAuthParams(t *testing.T) {
	cases := []struct {
		text string
		want string // count|error|cursor[|key=value@pos]
	}{
		{"user: pass\n", "1||2:1|user=pass@1:1"},
		{"\n# c\n  bob : se cret  # x\nnext: 1\n", "1||4:1|bob=se cret@3:3"},
		{"", "0||1:1"},
		{"[Asserts]\n", "0||1:1"},
		{"user pass\n", "0||1:1"},
		{"user: {{\n", "0|1:9 fatal Parsing literal: expecting '}}'|1:9"},
	}
	for _, c := range cases {
		r := testReader(c.text)
		kvs, err := basicAuthParams(r)
		got := fmt.Sprintf("%d|%s|%d:%d", len(kvs), describeError(err), r.here().Line, r.here().Col)
		if len(kvs) == 1 {
			got += fmt.Sprintf("|%s=%s@%d:%d", kvs[0].Key, kvs[0].Value, kvs[0].Line, kvs[0].Col)
		}
		if got != c.want {
			t.Errorf("basicAuthParams(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}
