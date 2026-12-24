//ff:func feature=manifest type=test control=sequence
//ff:what Source.At — 적힌 위치, 가장 가까운 조상, 문서 시작, 마지막 수단
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestSourceAt(t *testing.T) {
	s := &Source{File: "m.yaml", Positions: map[string]diagnostic.Pos{
		"":                                {File: "m.yaml", Line: 2, Col: 3},
		"backend.auth":                    {File: "m.yaml", Line: 5, Col: 3},
		"backend.http.trusted_proxies[0]": {File: "m.yaml", Line: 9, Col: 7},
	}}
	if got := s.At("backend.auth"); got.Line != 5 {
		t.Errorf("exact: %+v", got)
	}
	if got := s.At("backend.auth.mode"); got.Line != 5 {
		t.Errorf("missing key must be reported at its parent: %+v", got)
	}
	if got := s.At("backend.http.trusted_proxies[0].x"); got.Line != 9 {
		t.Errorf("ancestor through an index: %+v", got)
	}
	if got := s.At("nothing.here"); got.Line != 2 || got.Col != 3 {
		t.Errorf("must fall back to the document start: %+v", got)
	}
	bare := &Source{File: "x.yaml"}
	if got := bare.At("a.b"); got != (diagnostic.Pos{File: "x.yaml", Line: 1, Col: 1}) {
		t.Errorf("last resort: %+v", got)
	}
}
