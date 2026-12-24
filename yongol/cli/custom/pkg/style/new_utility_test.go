//ff:func feature=style type=test control=iteration dimension=1
//ff:what newUtility — 앞뒤 ! 를 Important로, 괄호 밖 콜론을 변형과 바탕의 경계로 나누고 위치를 매기는지 본다
package style

import "testing"

func TestNewUtility(t *testing.T) {
	src := []byte("ab\ncd")
	s := &Sheet{File: "style.css", lines: lineStarts(src)}
	cases := []struct {
		text string
		off  int
		want string
	}{
		{"p-4", 0, "p-4 [] base=p-4 important=false 1:1 off=0\n"},
		{"!p-4", 1, "!p-4 [] base=p-4 important=true 1:2 off=1\n"},
		{"p-4!", 3, "p-4! [] base=p-4 important=true 2:1 off=3\n"},
		{"!md:p-4!", 4, "!md:p-4! [\"md\"] base=p-4 important=true 2:2 off=4\n"},
		{"dark:hover:bg-primary/90", 0, "dark:hover:bg-primary/90 [\"dark\" \"hover\"] base=bg-primary/90 important=false 1:1 off=0\n"},
		{"[&:hover]:bg-[url(a:b)]", 0, "[&:hover]:bg-[url(a:b)] [\"[&:hover]\"] base=bg-[url(a:b)] important=false 1:1 off=0\n"},
		{"md:", 0, "md: [\"md\"] base= important=false 1:1 off=0\n"},
	}
	for _, tc := range cases {
		if got := paUtilities([]Utility{newUtility(s, tc.text, tc.off)}); got != tc.want {
			t.Errorf("newUtility(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}
