//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what lineCol — 줄 첫 비공백 바이트 열(공백·탭·CR 건너뜀), 줄 없음·빈 줄·0 이하 줄은 0
package tangdown

import "testing"

func TestLineCol(t *testing.T) {
	cases := []struct {
		src        string
		line, want int
	}{
		{"a", 0, 0},
		{"a", 1, 1},
		{"x\n \t- b", 2, 3},
		{"x\r\n \r\ny", 2, 0},
		{"x\r\n \r\ny", 3, 1},
		{"x\n", 5, 0},
		{"가\n  나", 2, 3},
	}
	for _, c := range cases {
		if got := lineCol([]byte(c.src), c.line); got != c.want {
			t.Errorf("lineCol(%q, %d) = %d, want %d", c.src, c.line, got, c.want)
		}
	}
}
