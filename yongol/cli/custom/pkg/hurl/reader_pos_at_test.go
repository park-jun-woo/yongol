//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.posAt — rune 색인의 파일·줄·바이트 열(시작 위치 반영, 줄바꿈 뒤 1열, 글 끝)
package hurl

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReaderPosAt(t *testing.T) {
	cases := []struct {
		i    int
		want diagnostic.Pos
	}{
		{0, diagnostic.Pos{File: "p.hurl", Line: 5, Col: 3}},
		{1, diagnostic.Pos{File: "p.hurl", Line: 5, Col: 4}},
		{2, diagnostic.Pos{File: "p.hurl", Line: 6, Col: 1}},
		{3, diagnostic.Pos{File: "p.hurl", Line: 6, Col: 3}},
		{4, diagnostic.Pos{File: "p.hurl", Line: 6, Col: 6}},
	}
	r := newReader("a\né日", diagnostic.Pos{File: "p.hurl", Line: 5, Col: 3}, &[]diagnostic.Diagnostic{})
	for _, c := range cases {
		if got := r.posAt(c.i); got != c.want || r.idx != 0 {
			t.Errorf("posAt(%d) = %v, idx %d; want %v, idx 0", c.i, got, r.idx, c.want)
		}
	}
}
