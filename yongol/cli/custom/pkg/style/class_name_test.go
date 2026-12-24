//ff:func feature=style type=test control=iteration dimension=1
//ff:what className — "." 바로 뒤 식별자 하나뿐인 선택자에서만 클래스 이름을 돌려주는지 본다
package style

import "testing"

func TestClassName(t *testing.T) {
	cases := []struct {
		src, name string
		ok        bool
	}{
		{".btn", "btn", true},
		{" /*c*/ .btn-primary ", "btn-primary", true},
		{". btn", "", false},
		{".btn.primary", "", false},
		{".btn:hover", "", false},
		{".a .b", "", false},
		{"btn", "", false},
		{"#btn", "", false},
		{"*btn", "", false},
		{".", "", false},
		{"", "", false},
	}
	for _, tc := range cases {
		if name, ok := className(lex([]byte(tc.src))); name != tc.name || ok != tc.ok {
			t.Errorf("className(%q) = %q, %t; want %q, %t", tc.src, name, ok, tc.name, tc.ok)
		}
	}
}
