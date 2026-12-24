//ff:func feature=style type=test control=sequence
//ff:what ctxLabel — 바탕 맥락은 빈 문자열, 변형 맥락은 " [맥락]"
package style

import "testing"

func TestCtxLabel(t *testing.T) {
	if got := ctxLabel(""); got != "" {
		t.Errorf(`ctxLabel("") = %q, want ""`, got)
	}
	if got := ctxLabel("dark:hover"); got != " [dark:hover]" {
		t.Errorf(`ctxLabel("dark:hover") = %q, want " [dark:hover]"`, got)
	}
}
