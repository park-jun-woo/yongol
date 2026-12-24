//ff:func feature=features type=test control=sequence
//ff:what initialState — 처음 적은 상태의 이름, 상태가 없으면 ""
package features

import "testing"

func TestInitialState(t *testing.T) {
	if got := initialState([]State{{Name: "draft"}, {Name: "active"}}); got != "draft" {
		t.Errorf("got %q", got)
	}
	if got := initialState(nil); got != "" {
		t.Errorf("no states: %q", got)
	}
}
