//ff:func feature=opencli type=test control=sequence
//ff:what CheckFeatures — 복합 카탈로그에서 명령 path를 가진 op만 맞추고, 계약이 없는 app이면 그 path 위치로 알린다
package opencli

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestCommandsWithoutContract(t *testing.T) {
	catalog, _ := features.Parse("features.yaml", []byte("features:\n  - id: a\n    ops:\n      - {op: GetA, path: GET /a}\n      - op: Both\n        path: [POST /b, tool b]\n"))
	catalog.Mode = features.ModeMixed
	got := CheckFeatures(nil, catalog)
	if len(got) != 1 || got[0].Code != CodeFeature || got[0].Line != 6 || !strings.Contains(got[0].Message, `op "Both" has the command path "tool b"`) {
		t.Fatalf("no contract: %v", got)
	}
	both, routed := Command{OperationID: "Both"}, Command{OperationID: "GetA"}
	both.CommandLine, routed.CommandLine = "tool b", "tool a"
	if got := CheckFeatures(&Document{Commands: []Command{both}}, catalog); len(got) != 0 {
		t.Errorf("an op without a command is not missing one: %v", got)
	}
	if got := CheckFeatures(&Document{Commands: []Command{both, routed}}, catalog); len(got) != 1 || !strings.Contains(got[0].Message, `command "tool a"`) {
		t.Errorf("a command whose op lists only a route: %v", got)
	}
}
