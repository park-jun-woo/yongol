//ff:func feature=features type=test control=sequence
//ff:what readDiag — 경로·문구·안내를 담은 parse 단계 check FTP-001
package features

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReadDiag(t *testing.T) {
	d := readDiag("x/features.yaml", "no such file", "name it")
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "x/features.yaml"}, Phase: diagnostic.PhaseParse, Code: CodeRead, Level: diagnostic.LevelCheck, Message: "no such file", Advice: "name it"}
	if !diagnostic.Equal(d, want) {
		t.Errorf("%+v", d)
	}
}
