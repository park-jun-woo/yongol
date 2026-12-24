//ff:func feature=openapi type=test control=sequence
//ff:what loadDiagnostics — $ref 오류는 OAP-003(쓰는 곳마다), YAML 오류는 OAP-002, 나머지는 OAP-004
package openapi

import (
	"errors"
	"reflect"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestLoadDiagnostics(t *testing.T) {
	src := []byte("a:\n  $ref: '#/x'\nb:\n  $ref: '#/x'\n")
	got := loadDiagnostics("f.yaml", src, errors.New(`failed to resolve "x" in fragment in URI: "#/x"`))
	if want := []string{"2:3 OAP-003", "4:3 OAP-003"}; !reflect.DeepEqual(diagLines(got), want) {
		t.Errorf("ref: %v", got)
	}
	got = loadDiagnostics("f.yaml", src, errors.New("failed to unmarshal data: yaml error: yaml: line 3: bad"))
	if want := []string{"3:0 OAP-002"}; !reflect.DeepEqual(diagLines(got), want) {
		t.Errorf("syntax: %v", got)
	}
	got = loadDiagnostics("f.yaml", src, errors.New("invalid path item: value MUST be an object"))
	if len(got) != 1 || got[0].Code != CodeLoad || got[0].Phase != diagnostic.PhaseParse || got[0].Level != diagnostic.LevelCheck || got[0].Pos != (diagnostic.Pos{File: "f.yaml"}) || got[0].Message != "invalid path item: value MUST be an object" {
		t.Errorf("load: %v", got)
	}
}
