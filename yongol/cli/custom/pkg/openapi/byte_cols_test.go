//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what byteCols — 원문이 있는 파일의 열은 바이트로, 원문 없는 파일과 열 0은 그대로
package openapi

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestByteCols(t *testing.T) {
	srcs := map[string][]byte{"a.yaml": []byte("x: 1\n이름: {type: strin}\n")}
	got := byteCols(srcs, []diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "a.yaml", Line: 2, Col: 6}},
		{Pos: diagnostic.Pos{File: "a.yaml", Line: 2}},
		{Pos: diagnostic.Pos{File: "b.yaml", Line: 2, Col: 6}},
	})
	want := []diagnostic.Pos{{File: "a.yaml", Line: 2, Col: 10}, {File: "a.yaml", Line: 2}, {File: "b.yaml", Line: 2, Col: 6}}
	for i := range want {
		if got[i].Pos != want[i] {
			t.Errorf("%d: got %+v, want %+v", i, got[i].Pos, want[i])
		}
	}
}
