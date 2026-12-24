//ff:func feature=tangdown type=test control=sequence
//ff:what Set.HostRefs — 파싱 실패 문서는 건너뛰고 파싱된 문서의 hostRefs()를 경로 순으로 잇는다
package tangdown

import (
	"reflect"
	"testing"
)

func TestSetHostRefs(t *testing.T) {
	d, diags := ParseFile("testdata/zenflow/services/workflow/ActivateWorkflow.md", KindFlow, "ko")
	if len(diags) != 0 {
		t.Fatalf("parse: %v", diags)
	}
	want := d.hostRefs()
	if len(want) == 0 {
		t.Fatal("example has no hostRefs")
	}
	s := &Set{Docs: []*Document{{Path: "services/broken.md", Kind: KindFlow}, d, {Path: "services/broken2.md", Kind: KindFlow}}}
	if got := s.HostRefs(); !reflect.DeepEqual(got, want) {
		t.Errorf("HostRefs = %+v, want %+v", got, want)
	}
	if got := (&Set{}).HostRefs(); got != nil {
		t.Errorf("empty set = %+v", got)
	}
}
