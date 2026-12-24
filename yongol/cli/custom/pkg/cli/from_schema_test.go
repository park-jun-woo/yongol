//ff:func feature=cli type=test control=sequence
//ff:what fromSchema — 위치·코드·문구를 옮기고 수준·단계는 코드 글자에서
package cli

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFromSchema(t *testing.T) {
	got := fromSchema([]schema.Diagnostic{{Pos: schema.Pos{File: "a", Line: 1, Col: 2}, Code: "PGP-002", Message: "m"}})
	want := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "a", Line: 1, Col: 2}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: "PGP-002", Message: "m"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
