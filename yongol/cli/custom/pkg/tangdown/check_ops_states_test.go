//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what CheckOps — zenflow 예제와 features 상태: 간선이 같으면 YGV-042 없음, 쓰지 않는 전이 둘은 YGL-004
package tangdown

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestCheckOpsStates(t *testing.T) {
	s := pairSet(t, "testdata/zenflow", "ko")
	rw := map[string]features.CRUD{"workflows": "RU"}
	f := &features.Document{
		Tables: map[string]features.Table{"workflows": {States: []features.State{
			{Name: "draft", Next: []string{"active"}}, {Name: "active", Next: []string{"paused", "archived"}}, {Name: "paused", Next: []string{"active"}}, {Name: "archived"},
		}}},
		Features: []features.Feature{
			{ID: "workflow", Ops: []features.Op{{OperationID: "CreateWorkflow", Data: map[string]features.CRUD{"workflows": "C"}}, {OperationID: "ActivateWorkflow", Data: rw}, {OperationID: "ExecuteWorkflow", Data: rw}}},
			{ID: "auth", Ops: []features.Op{{OperationID: "Login"}}},
			{ID: "webhook", Topics: []features.Topic{{Topic: "workflow.executed", Handle: "OnWorkflowExecuted", Data: map[string]features.CRUD{"workflows": "U"}}}},
		},
	}
	var got []string
	for _, d := range CheckOps(s, f) {
		switch d.Code {
		case CodeStateEdges, CodeUnusedTransition:
			got = append(got, d.Code+" "+filepath.ToSlash(d.Pos.File)+" "+d.Message)
		}
	}
	want := []string{
		CodeUnusedTransition + ` testdata/zenflow/services/workflows.md transition case "active → paused" of table "workflows" is judged by no operation or handler document`,
		CodeUnusedTransition + ` testdata/zenflow/services/workflows.md transition case "active → archived" of table "workflows" is judged by no operation or handler document`,
	}
	if len(got) != len(want) {
		t.Fatalf("got %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("diag %d = %q, want %q", i, got[i], want[i])
		}
	}
}
