//ff:func feature=csst type=test control=sequence
//ff:what endsIn — 이름 끝(뒤가 글자·숫자·_·-가 아님)에서만 찾는다: /투명도·var()·글 끝은 찾고 더 긴 이름은 아니다
package csst

import "testing"

func TestEndsIn(t *testing.T) {
	for text, want := range map[string]bool{
		"bg-primary":                  true,
		"hover:bg-primary/90":         true,
		"color: var(--color-primary)": true,
		"bg-primary-hover":            false,
		"bg-primary_x bg-primary2":    false,
		"bg-primary-x bg-primary y":   true,
		"":                            false,
	} {
		if got := endsIn(text, "-primary"); got != want {
			t.Errorf("%q: %v", text, got)
		}
	}
	if endsIn("abc", "") {
		t.Error("empty s")
	}
}
