//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what reader.here — 커서의 파일·줄·바이트 열(줄 첫머리, 다바이트 글자 뒤, 글 끝)
package hurl

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReaderHere(t *testing.T) {
	cases := []struct {
		idx  int
		want diagnostic.Pos
	}{
		{0, diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}},
		{1, diagnostic.Pos{File: "t.hurl", Line: 1, Col: 3}},
		{2, diagnostic.Pos{File: "t.hurl", Line: 1, Col: 4}},
		{3, diagnostic.Pos{File: "t.hurl", Line: 2, Col: 1}},
		{4, diagnostic.Pos{File: "t.hurl", Line: 2, Col: 2}},
	}
	r := testReader("éb\nc")
	for _, c := range cases {
		r.idx = c.idx
		if got := r.here(); got != c.want || r.idx != c.idx {
			t.Errorf("here() at %d = %v, idx %d; want %v", c.idx, got, r.idx, c.want)
		}
	}
}
