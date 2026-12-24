//ff:func feature=style type=test control=iteration dimension=1
//ff:what prefixed — 변형 맥락마다 접두사+선언된 키인 마지막 유틸리티를 고르고 불투명도 수식자·미선언 키는 뺀다
package style

import "testing"

func TestPrefixed(t *testing.T) {
	c := Component{Utilities: []Utility{
		{Text: "bg-primary", Base: "bg-primary"},
		{Text: "bg-primary/50", Base: "bg-primary/50"},
		{Text: "dark:bg-ink", Variants: []string{"dark"}, Base: "bg-ink"},
		{Text: "dark:hover:bg-primary", Variants: []string{"dark", "hover"}, Base: "bg-primary"},
		{Text: "dark:hover:bg-ink", Variants: []string{"dark", "hover"}, Base: "bg-ink"},
		{Text: "hover:bg-empty", Variants: []string{"hover"}, Base: "bg-empty"},
		{Text: "focus:bg-red", Variants: []string{"focus"}, Base: "bg-red"},
		{Text: "text-primary", Base: "text-primary"},
	}}
	values := map[string]string{"primary": "#fff", "ink": "#000", "empty": ""}
	got := prefixed(c, "bg-", values)
	want := map[string]string{"": "bg-primary", "dark": "dark:bg-ink", "dark:hover": "dark:hover:bg-ink"}
	if len(got) != len(want) {
		t.Fatalf("prefixed = %+v, want contexts %v", got, want)
	}
	for ctx, text := range want {
		if got[ctx].Text != text {
			t.Errorf("context %q: %q, want %q", ctx, got[ctx].Text, text)
		}
	}
}
