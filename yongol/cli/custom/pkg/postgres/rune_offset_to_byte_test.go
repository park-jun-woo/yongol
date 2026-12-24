//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what runeOffsetToByte — n번째 문자의 바이트 오프셋(여러 바이트 문자 포함), 넘치면 본문 길이
package postgres

import "testing"

func TestRuneOffsetToByte(t *testing.T) {
	cases := []struct {
		text string
		n    int
		want int
	}{
		{"가a나", 0, 0},
		{"가a나", 1, 3},
		{"가a나", 2, 4},
		{"가a나", 3, 7}, // exactly the length
		{"가a나", 9, 7}, // beyond
		{"", 0, 0},
		{"abc", 2, 2},
	}
	for _, tc := range cases {
		if got := runeOffsetToByte(tc.text, tc.n); got != tc.want {
			t.Errorf("runeOffsetToByte(%q, %d) = %d, want %d", tc.text, tc.n, got, tc.want)
		}
	}
}
