//ff:func feature=style type=test control=sequence
//ff:what (*parser).checkTokens — 어휘가 깨진 토큰마다 CSP-002를 그 위치에 보고하고 커서는 옮기지 않는지 본다
package style

import (
	"strings"
	"testing"
)

func TestParserCheckTokens(t *testing.T) {
	p := paParser("a\x00 \"b\n url(a b) /* open")
	p.checkTokens()
	expectDiags(t, p.diags, "CSP-002 1:2", "CSP-002 1:4", "CSP-002 2:2", "CSP-002 2:11")
	want := "NUL byte | \nstring is not closed on its line | \nmalformed url() | \ncomment is not closed by */ | \n"
	if got := paMessages(p.diags); got != want || p.i != 0 {
		t.Errorf("messages %q (i=%d), want %q", got, p.i, want)
	}
	clean := paParser("@theme { --color-a: red; } /* ok */")
	clean.checkTokens()
	if len(clean.diags) != 0 || !strings.Contains(paTexts(clean.toks), "red") {
		t.Errorf("clean source reported %v", clean.diags)
	}
}
