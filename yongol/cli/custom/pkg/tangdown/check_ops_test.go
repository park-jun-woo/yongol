//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what CheckOps — 카탈로그 없으면 검사 없음, 빠진 op 문서는 features 위치, 다른 폴더·로컬 업무·동명 업무는 허용
package tangdown

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckOps(t *testing.T) {
	op := func(path, name string) *Document {
		return &Document{Path: path, Kind: KindFlow, Source: []byte("a\nb\nc\n"), AST: &ast.Document{Subject: name, Provides: []ast.Endpoint{{Name: name, Line: 3}}}}
	}
	s := &Set{Docs: []*Document{
		op("services/other/nested/ActivateWorkflow.md", "ActivateWorkflow"),
		{Path: "services/auth/Broken.md", Kind: KindFlow},
		op("services/CreateWorkflow.md", "CreateWorkflow"),
		op("services/workflow/Extra.md", "Extra"),
		op("services/workflows.md", "workflows"),
		op("services/webhook/OnWorkflowExecuted.md", "OnWorkflowExecuted"),
		op("services/workflow/duplicate.md", "ActivateWorkflow"),
	}}
	s.Docs[4].Kind = KindResource
	if got := CheckOps(s, nil); got != nil {
		t.Errorf("nil catalog = %v", got)
	}
	at := diagnostic.Pos{File: "features.yaml", Line: 9, Col: 9}
	at2 := diagnostic.Pos{File: "features.yaml", Line: 20, Col: 9}
	f := &features.Document{
		Features: []features.Feature{
			{ID: "workflow", Ops: []features.Op{{OperationID: "CreateWorkflow"}, {OperationID: "ActivateWorkflow"}, {OperationID: "ArchiveWorkflow"}}},
			{ID: "webhook", Topics: []features.Topic{{Topic: "workflow.executed", Handle: "OnWorkflowExecuted"}, {Topic: "workflow.executed", Handle: "OnMissing"}}},
		},
		Source: &features.Source{File: "features.yaml", Positions: map[string]diagnostic.Pos{"features[0].ops[2].op": at, "features[1].topics[1].handle": at2}},
	}
	got := CheckOps(s, f)
	want := []struct {
		pos diagnostic.Pos
		msg string
	}{
		{at, `op "ArchiveWorkflow" of feature "workflow" has no document (services/**/ArchiveWorkflow.md with endpoint "ArchiveWorkflow")`},
		{at2, `handle "OnMissing" of feature "webhook" has no document (services/**/OnMissing.md with endpoint "OnMissing")`},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d diags %v", len(got), got)
	}
	for i, w := range want {
		if got[i].Pos != w.pos || got[i].Message != w.msg || got[i].Code != CodeOpDocument {
			t.Errorf("diag %d = %+v, want %v %q", i, got[i], w.pos, w.msg)
		}
	}
}
