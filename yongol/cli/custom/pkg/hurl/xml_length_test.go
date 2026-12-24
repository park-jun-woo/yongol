//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what xmlLength — 뿌리 요소 끝까지의 바이트 길이(선언·중첩·뒤 글 무시, 다른 인코딩 선언), 끝나지 않거나 틀린 XML은 실패 위치
package hurl

import "testing"

func TestXMLLength(t *testing.T) {
	cases := []struct {
		in string
		n  int
		ok bool
	}{
		{"<a/>", 4, true},
		{"<a><b/>x</a> trailing", 12, true},
		{"<a><a></a></a><b/>", 14, true},
		{"<?xml version=\"1.0\"?>\n<!-- c --><a>é</a>\n", 41, true},
		{"<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><a/>", 47, true},
		{"<a>", 3, false},
		{"<a><b>\n", 7, false},
		{"<a></b>", 7, false},
		{"", 0, false},
		{"x", 1, false},
	}
	for _, c := range cases {
		if n, ok := xmlLength(c.in); n != c.n || ok != c.ok {
			t.Errorf("xmlLength(%q) = %d, %v; want %d, %v", c.in, n, ok, c.n, c.ok)
		}
	}
}
