//ff:func feature=manifest type=test control=sequence
//ff:what judgment.internal — 원인 문구를 그대로 담은 MFV-056 진단 하나를 manifest 파일 위치에 더한다
package manifest

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestJudgmentInternal(t *testing.T) {
	j := newJudgment(nil, &Source{File: "specs/manifest.yaml"})
	j.internal("tangine: boom")
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "specs/manifest.yaml"}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: "MFV-056",
		Message: "internal error: the rule graph could not be built or evaluated: tangine: boom"}
	if len(j.diags) != 1 || !diagnostic.Equal(j.diags[0], want) {
		t.Fatalf("got %+v, want %+v", j.diags, want)
	}
}
