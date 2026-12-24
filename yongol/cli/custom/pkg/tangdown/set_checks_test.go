//ff:func feature=tangdown type=test control=sequence
//ff:what Set.Checks — 파싱 실패 문서는 건너뛰고 파싱된 문서의 checks()를 경로 순으로 잇는다
package tangdown

import (
	"reflect"
	"testing"
)

func TestSetChecks(t *testing.T) {
	d, diags := ParseFile("testdata/zenflow/services/workflow/ActivateWorkflow.md", KindFlow, "ko")
	if len(diags) != 0 {
		t.Fatalf("parse: %v", diags)
	}
	res, diags := ParseFile("testdata/zenflow/services/workflows.md", KindResource, "ko")
	if len(diags) != 0 {
		t.Fatalf("parse: %v", diags)
	}
	s := &Set{Docs: []*Document{{Path: "services/broken.md", Kind: KindFlow}, d, {Path: "services/broken2.md", Kind: KindFlow}, res}}
	want := d.checks(s.caseOwners())
	if len(want) == 0 || want[0].Table != "workflows" {
		t.Fatalf("example checks = %+v", want)
	}
	if got := s.Checks(); !reflect.DeepEqual(got, want) {
		t.Errorf("Checks = %+v, want %+v", got, want)
	}
	if got := (&Set{}).Checks(); got != nil {
		t.Errorf("empty set = %+v", got)
	}
}
