//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what literalValue — 고정 글 하나가 리터럴 조각 하나짜리 문자열 Value가 되는지(빈 글, 다바이트 글)
package hurl

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestLiteralValue(t *testing.T) {
	cases := []struct {
		pos  diagnostic.Pos
		text string
	}{
		{diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}, "abc"},
		{diagnostic.Pos{File: "t.hurl", Line: 3, Col: 7}, ""},
		{diagnostic.Pos{File: "a.hurl", Line: 9, Col: 2}, "é{{x}}"},
	}
	for _, c := range cases {
		v := literalValue(c.pos, c.text)
		if v.Pos != c.pos || v.Kind != KindString || v.Template == nil || v.Template.Pos != c.pos {
			t.Fatalf("literalValue(%v, %q) = %+v, want string at %v", c.pos, c.text, v, c.pos)
		}
		parts := v.Template.Parts
		if len(parts) != 1 || parts[0].Text != c.text || parts[0].Placeholder != nil {
			t.Errorf("literalValue(%v, %q) parts = %+v, want one literal part", c.pos, c.text, parts)
		}
	}
}
