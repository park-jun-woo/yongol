//ff:func feature=openapi type=test control=iteration dimension=1
//ff:what orderDiagnostics — 파일·줄·열·코드 순, 같으면 메시지 순
package openapi

import (
	"reflect"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestOrderDiagnostics(t *testing.T) {
	ds := orderDiagnostics([]diagnostic.Diagnostic{
		{Pos: diagnostic.Pos{File: "b"}, Code: "OAV-001", Message: "a"},
		{Pos: diagnostic.Pos{File: "a", Line: 2, Col: 1}, Code: "OAV-001", Message: "z"},
		{Pos: diagnostic.Pos{File: "a", Line: 2, Col: 1}, Code: "OAV-001", Message: "b"},
		{Pos: diagnostic.Pos{File: "a", Line: 2, Col: 1}, Code: "OAP-003", Message: "z"},
		{Pos: diagnostic.Pos{File: "a", Line: 1, Col: 9}, Code: "OAV-002", Message: "z"},
	})
	var got []string
	for _, d := range ds {
		got = append(got, d.File+" "+d.Code+" "+d.Message)
	}
	want := []string{"a OAV-002 z", "a OAP-003 z", "a OAV-001 b", "a OAV-001 z", "b OAV-001 a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
