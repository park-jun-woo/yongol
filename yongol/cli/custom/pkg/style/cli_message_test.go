//ff:func feature=style type=test control=iteration dimension=1
//ff:what cliMessage 시험 — 색 코드를 떼고 마지막 "Error: " 뒤 한 줄, 없으면 출력 전체를 다듬어 돌려준다
package style

import "testing"

func TestCLIMessage(t *testing.T) {
	cases := []struct {
		out  string
		want string
	}{
		{"≈ tailwindcss v4.3.5\n\n\x1b[31mError:\x1b[39m\n\x1b[2m┌\x1b[22m\n\x1b[2m│\x1b[22m Error: Cannot apply unknown utility class `bg-nosuch`\n\x1b[2m└\x1b[22m", "Cannot apply unknown utility class `bg-nosuch`"},
		{"Error: first\nError: \x1b[1msecond\x1b[22m  \nmore", "second"},
		{"Error: last line without newline  ", "last line without newline"},
		{"  \x1b[31mspawn failed\x1b[39m\n", "spawn failed"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := cliMessage([]byte(tc.out)); got != tc.want {
			t.Errorf("cliMessage(%q) = %q, want %q", tc.out, got, tc.want)
		}
	}
}
