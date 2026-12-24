//ff:func feature=style type=test control=iteration dimension=1
//ff:what darkStrategy — 공백·따옴표를 무시하고 공식 class·data-theme 꼴만 알아보며 나머지는 ""인지 본다
package style

import "testing"

func TestDarkStrategy(t *testing.T) {
	cases := []struct{ sel, want string }{
		{"(&:where(.dark, .dark *))", DarkClass},
		{"( &:where( .dark , .dark * ) )", DarkClass},
		{"(&:where([data-theme=dark], [data-theme=dark] *))", DarkData},
		{`(&:where([data-theme="dark"], [data-theme='dark'] *))`, DarkData},
		{"&:where(.dark, .dark *)", ""},
		{"(&:is(.dark *))", ""},
		{"(&:where(.dark *))", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := darkStrategy(tc.sel); got != tc.want {
			t.Errorf("darkStrategy(%q) = %q, want %q", tc.sel, got, tc.want)
		}
	}
}
