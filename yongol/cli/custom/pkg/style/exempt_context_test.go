//ff:func feature=style type=test control=iteration dimension=1
//ff:what exemptContext — disabled와 group-disabled 같은 -disabled 변형이 있는 맥락만 대비 판정에서 면제한다
package style

import "testing"

func TestExemptContext(t *testing.T) {
	cases := []struct {
		ctx  string
		want bool
	}{
		{"", false},
		{"hover", false},
		{"disabled", true},
		{"dark:disabled", true},
		{"group-disabled:hover", true},
		{"peer-disabled", true},
		{"disabledx", false},
		{"aria-disabled-x", false}, {"dark:aria-disabled:focus", true}, {"undisabled", false},
	}
	for _, tc := range cases {
		if got := !lowContrast(tc.ctx, 1, 14, 400); got != tc.want {
			t.Errorf("exemptContext(%q) = %v, want %v", tc.ctx, got, tc.want)
		}
	}
}
