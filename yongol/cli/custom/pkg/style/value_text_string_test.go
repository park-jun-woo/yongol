//ff:func feature=style type=test control=sequence
//ff:what valueText — 문자열 안 공백은 그대로, 토큰 사이 공백·주석 묶음은 한 칸
package style

import "testing"

func TestValueTextString(t *testing.T) {
	got := valueText(lex([]byte(" \"Noto  Sans\" /* c */ \n , serif ")))
	if want := `"Noto  Sans" , serif`; got != want {
		t.Errorf("valueText = %q, want %q", got, want)
	}
	if got := valueText(lex([]byte("/* only */ "))); got != "" {
		t.Errorf("comment only = %q", got)
	}
}
