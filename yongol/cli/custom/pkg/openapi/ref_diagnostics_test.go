//ff:func feature=openapi type=test control=sequence
//ff:what refDiagnostics — $ref를 쓰는 곳마다 진단, 원문에 없으면 파일에 하나
package openapi

import (
	"reflect"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestRefDiagnostics(t *testing.T) {
	src := []byte("a:\n  $ref: x.yaml\nb: [{$ref: x.yaml}]\n")
	got := refDiagnostics("f.yaml", src, "x.yaml", "m")
	if want := []string{"2:3 OAP-003", "3:6 OAP-003"}; !reflect.DeepEqual(diagLines(got), want) || got[0].Message != "m" || got[0].Level != diagnostic.LevelCheck || got[0].Phase != diagnostic.PhaseParse {
		t.Errorf("found: %v", got)
	}
	got = refDiagnostics("f.yaml", src, "other.yaml", "m")
	if len(got) != 1 || got[0].Pos != (diagnostic.Pos{File: "f.yaml"}) || got[0].Code != CodeRef {
		t.Errorf("not found: %v", got)
	}
}
