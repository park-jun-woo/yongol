//ff:func feature=features type=test control=sequence
//ff:what lockDiag — 키 경로 위치에 validate·check 진단을 만들고 조언에 잠금 파일 이름을 적는다
package features

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestLockDiag(t *testing.T) {
	doc := mustParse(t, exampleFeatures())
	d := lockDiag(doc, "features[1].name", CodeLockChanged, "m")
	want := diagnostic.Pos{File: "features.yaml", Line: 28, Col: 5}
	if d.Pos != want || d.Phase != diagnostic.PhaseValidate || d.Level != diagnostic.LevelCheck || d.Code != "FTV-020" || d.Message != "m" || !strings.Contains(d.Advice, ".yongol") {
		t.Errorf("got %+v", d)
	}
}
