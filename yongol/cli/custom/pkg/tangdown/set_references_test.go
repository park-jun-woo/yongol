//ff:func feature=tangdown type=test control=sequence
//ff:what Set.References — 파싱 실패 문서는 건너뛰고 파싱된 문서의 references()를 경로 순으로 잇는다
package tangdown

import (
	"reflect"
	"testing"
)

func TestSetReferences(t *testing.T) {
	d, diags := ParseFile("testdata/zenflow/services/workflow/ActivateWorkflow.md", KindFlow, "ko")
	if len(diags) != 0 {
		t.Fatalf("parse: %v", diags)
	}
	want := d.references()
	if len(want) == 0 {
		t.Fatal("example has no references")
	}
	s := &Set{Docs: []*Document{{Path: "services/broken.md", Kind: KindFlow}, d, {Path: "services/broken2.md", Kind: KindFlow}}}
	if got := s.References(); !reflect.DeepEqual(got, want) {
		t.Errorf("References = %+v, want %+v", got, want)
	}
	if got := (&Set{}).References(); got != nil {
		t.Errorf("empty set = %+v", got)
	}
}
