//ff:func feature=style type=test control=iteration dimension=1
//ff:what expandHex — 3·4자리 hex는 자리마다 두 번 쓰고 6·8자리는 그대로 둔다
package style

import "testing"

func TestExpandHex(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"fff", "ffffff"},
		{"f0a8", "ff00aa88"},
		{"123456", "123456"},
		{"12345678", "12345678"},
	}
	for _, tc := range cases {
		if got := expandHex(tc.in); got != tc.want {
			t.Errorf("expandHex(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
