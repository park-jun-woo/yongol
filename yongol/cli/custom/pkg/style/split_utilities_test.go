//ff:func feature=style type=test control=iteration dimension=1
//ff:what splitUtilities — @apply 뒤 토큰을 공백·주석에서만 끊어 px-0.5 같은 여러 토큰 클래스를 하나로 두고 첫 토큰 위치를 매기는지 본다
package style

import "testing"

func TestSplitUtilities(t *testing.T) {
	cases := []struct{ src, want string }{
		{"", ""},
		{" /* c */ ", ""},
		{"px-0.5", "px-0.5 [] base=px-0.5 important=false 1:1 off=0\n"},
		{"a/*c*/b", "a [] base=a important=false 1:1 off=0\nb [] base=b important=false 1:7 off=6\n"},
		{" hover:bg-x/50\n  !p-4 ", "hover:bg-x/50 [\"hover\"] base=bg-x/50 important=false 1:2 off=1\n!p-4 [] base=p-4 important=true 2:3 off=17\n"},
		{"가 w-[10px]", "가 [] base=가 important=false 1:1 off=0\nw-[10px] [] base=w-[10px] important=false 1:5 off=4\n"},
	}
	for _, tc := range cases {
		b := []byte(tc.src)
		s := &Sheet{File: "style.css", lines: lineStarts(b)}
		if got := paUtilities(splitUtilities(s, lex(b))); got != tc.want {
			t.Errorf("splitUtilities(%q) =\n%s\nwant\n%s", tc.src, got, tc.want)
		}
	}
}
