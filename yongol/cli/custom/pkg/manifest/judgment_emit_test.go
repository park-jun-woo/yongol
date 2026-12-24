//ff:func feature=manifest type=test control=sequence
//ff:what judgment.emit — 발견마다 위치·ID·수준·단계(validate)·메시지·근거를 단 진단 하나
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestJudgmentEmit(t *testing.T) {
	src := &Source{File: "m.yaml", Positions: map[string]diagnostic.Pos{"backend": {File: "m.yaml", Line: 3, Col: 1}}}
	j := newJudgment(nil, src)
	j.emit(rule{ID: CodeMFL008}, []Finding{{Path: "backend.rate_limit", Message: "x"}, {Path: "backend", Message: "y"}}, []string{"b"})
	if len(j.diags) != 2 {
		t.Fatalf("diags %v", j.diags)
	}
	d := j.diags[0]
	if d.Line != 3 || d.Col != 1 || d.Code != "MFL-008" || d.Level != diagnostic.LevelLint || d.Phase != diagnostic.PhaseValidate || d.Message != "x" || d.Basis[0] != "b" {
		t.Errorf("diagnostic %+v", d)
	}
}
