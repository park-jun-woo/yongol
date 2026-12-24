//ff:func feature=style type=test control=iteration dimension=1
//ff:what lineStarts — \n만 줄을 끊고 줄마다 시작 바이트 위치를 돌려주는지 본다
package style

import (
	"fmt"
	"testing"
)

func TestLineStarts(t *testing.T) {
	cases := []struct{ src, want string }{
		{"", "[0]"},
		{"a", "[0]"},
		{"a\nb\n", "[0 2 4]"},
		{"\n\n", "[0 1 2]"},
		{"a\r\nb\rc", "[0 3]"},
		{"가\n나", "[0 4]"},
	}
	for _, tc := range cases {
		if got := fmt.Sprint(lineStarts([]byte(tc.src))); got != tc.want {
			t.Errorf("lineStarts(%q) = %s, want %s", tc.src, got, tc.want)
		}
	}
}
