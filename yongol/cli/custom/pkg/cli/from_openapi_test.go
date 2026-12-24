//ff:func feature=cli type=test control=sequence
//ff:what fromOpenAPI — 위치·코드·수준·문구를 옮기고 단계는 코드 글자에서
package cli

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFromOpenAPI(t *testing.T) {
	got := fromOpenAPI([]openapi.Diagnostic{{Pos: openapi.Pos{File: "a", Line: 1, Col: 2}, Code: "OAV-001", Level: openapi.LevelCheck, Message: "m"}})
	want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "a", Line: 1, Col: 2}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: "OAV-001", Message: "m"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
