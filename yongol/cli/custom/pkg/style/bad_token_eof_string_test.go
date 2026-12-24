//ff:func feature=style type=test control=sequence
//ff:what badToken — 원문 끝에서 닫히지 않은 문자열(렉서가 String으로 냄)도 어휘 오류
package style

import (
	"testing"

	"github.com/tdewolff/parse/v2/css"
)

func TestBadTokenEOFString(t *testing.T) {
	if got := badToken(tok{tt: css.StringToken, text: `"abc`}); got == "" {
		t.Error("unclosed string at the end is not reported")
	}
	if got := badToken(tok{tt: css.StringToken, text: `"`}); got == "" {
		t.Error("lone quote is not reported")
	}
	if got := badToken(tok{tt: css.StringToken, text: `'abc'`}); got != "" {
		t.Errorf("closed string reported: %q", got)
	}
	_, diags := Parse("style.css", []byte("@import \"tailwindcss"))
	expectDiags(t, diags, "CSP-002 1:1", "CSP-002 1:9")
}
