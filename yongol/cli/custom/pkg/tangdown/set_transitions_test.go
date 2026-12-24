//ff:func feature=tangdown type=test control=sequence
//ff:what Set.Transitions — 파싱 실패 문서는 건너뛰고 파싱된 문서의 transitions()를 경로 순으로 잇는다
package tangdown

import (
	"reflect"
	"testing"
)

func TestSetTransitions(t *testing.T) {
	d, diags := ParseFile("testdata/zenflow/services/workflows.md", KindResource, "ko")
	if len(diags) != 0 {
		t.Fatalf("parse: %v", diags)
	}
	want := d.transitions()
	if len(want) == 0 {
		t.Fatal("example has no transitions")
	}
	s := &Set{Docs: []*Document{{Path: "services/broken.md", Kind: KindResource}, d, {Path: "services/broken2.md", Kind: KindResource}}}
	if got := s.Transitions(); !reflect.DeepEqual(got, want) {
		t.Errorf("Transitions = %+v, want %+v", got, want)
	}
	if got := (&Set{}).Transitions(); got != nil {
		t.Errorf("empty set = %+v", got)
	}
}
