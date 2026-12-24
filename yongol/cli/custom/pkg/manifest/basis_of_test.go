//ff:func feature=manifest type=test control=sequence
//ff:what basisOf — 성립하지 않은 면제와 (lint면) 면제 목록에 없음을 적는다
package manifest

import (
	"reflect"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestBasisOf(t *testing.T) {
	trace := []tangine.TraceEntry{
		{Backing: tangine.Backing{node{Kind: kindCond, Name: string(XProxy)}}},
		{Backing: tangine.Backing{node{Kind: kindCond, Name: string(XCookie)}}, Activated: true},
	}
	got := basisOf(rule{ID: CodeMFL008, Except: []Cond{XProxy, XCookie}}, trace)
	if want := []string{"except X-PROXY does not hold", "not waived"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := basisOf(rule{ID: CodeMFV001}, trace); got != nil {
		t.Errorf("check rule without exceptions: %v", got)
	}
}
