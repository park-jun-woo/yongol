//ff:func feature=manifest type=test control=sequence
//ff:what defeatersOf — 성립한 면제, 면제 목록 사유, 가림을 적는다
package manifest

import (
	"reflect"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestDefeatersOf(t *testing.T) {
	trace := []tangine.TraceEntry{
		{Backing: tangine.Backing{node{Kind: kindCond, Name: string(XProxy)}}, Activated: true},
		{Backing: tangine.Backing{node{Kind: kindCond, Name: string(XCookie)}}},
		{Backing: tangine.Backing{node{Kind: kindWaiver, Name: "MFL-008"}}, Activated: true, Evidence: "edge"},
	}
	r := rule{ID: "MFL-008", Except: []Cond{XProxy, XCookie}}
	got := defeatersOf(r, tangine.TraceEntry{Excluded: true}, trace)
	if want := []string{"except X-PROXY", "waiver: edge", "superseded"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := defeatersOf(rule{ID: "X"}, tangine.TraceEntry{}, trace); got != nil {
		t.Errorf("nothing defeated X: %v", got)
	}
}
