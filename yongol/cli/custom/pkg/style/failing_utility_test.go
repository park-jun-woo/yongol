//ff:func feature=style type=test control=iteration dimension=1
//ff:what failingUtility 시험 — 모르는 유틸리티·모르는 변형 오류에서 유틸리티를 꺼내고, 다른 오류는 ""
package style

import "testing"

func TestFailingUtility(t *testing.T) {
	cases := []struct {
		message string
		want    string
	}{
		{"Cannot apply unknown utility class `bg-nosuch`", "bg-nosuch"},
		{"Cannot apply utility class `foo:px-2` because the `foo` variant does not exist.", "foo:px-2"},
		{"Cannot apply unknown utility class `dark:hover:bg-primary/90!`", "dark:hover:bg-primary/90!"},
		{"Can't resolve 'tailwindcss' in '/tmp/x'", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := failingUtility(tc.message); got != tc.want {
			t.Errorf("failingUtility(%q) = %q, want %q", tc.message, got, tc.want)
		}
	}
}
