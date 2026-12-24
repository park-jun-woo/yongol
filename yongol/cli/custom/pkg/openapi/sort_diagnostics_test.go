//ff:func feature=openapi type=test control=sequence
//ff:what sortDiagnostics — 파일·줄·열·코드·메시지 순, 같은 것은 원래 순서
package openapi

import (
	"reflect"
	"testing"
)

func TestSortDiagnostics(t *testing.T) {
	ds := []Diagnostic{
		{Pos: Pos{File: "b", Line: 1}},
		{Pos: Pos{File: "a", Line: 2}},
		{Pos: Pos{File: "a", Line: 1, Col: 3}},
		{Pos: Pos{File: "a", Line: 1, Col: 1}, Code: "Z"},
		{Pos: Pos{File: "a", Line: 1, Col: 1}, Code: "A"},
	}
	got := sortDiagnostics(ds)
	want := []Diagnostic{
		{Pos: Pos{File: "a", Line: 1, Col: 1}, Code: "A"},
		{Pos: Pos{File: "a", Line: 1, Col: 1}, Code: "Z"},
		{Pos: Pos{File: "a", Line: 1, Col: 3}},
		{Pos: Pos{File: "a", Line: 2}},
		{Pos: Pos{File: "b", Line: 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
