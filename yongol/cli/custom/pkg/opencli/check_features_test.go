//ff:func feature=opencli type=test control=sequence
//ff:what CheckFeatures — 진단 전용 입력 이름과 명령이 빠진 기능의 독립 판정 확인
package opencli

import (
	"testing"

	"github.com/bcdxn/opencli/spec"
	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestCheckFeatures(t *testing.T) {
	cmd := Command{OperationID: "Inspect"}
	cmd.CommandLine = "sample inspect"
	cmd.Flags = []spec.FlagItem{{Name: "catalog"}}
	doc := &Document{Commands: []Command{cmd}}
	ops := []features.Op{{OperationID: "Inspect", Path: cmd.CommandLine, Diagnostics: []features.DiagnosticEntry{{}}}, {OperationID: "Missing", Path: "sample missing"}}
	catalog := &features.Document{Mode: features.ModeCLI, Features: []features.Feature{{Ops: ops}}}
	got := CheckFeatures(doc, catalog)
	if len(got) != 2 || got[0].Code != CodeCommand || got[1].Code != CodeFeature {
		t.Fatal(got)
	}
	ops[0].Diagnostics = nil
	catalog.Features[0].Ops = ops[:1]
	// 같은 op를 여러 번 대조해도 두 번째 비교에서 선언 경로가 사라지면 안 된다.
	doc.Commands = append(doc.Commands, cmd)
	if got := CheckFeatures(doc, catalog); len(got) != 0 {
		t.Fatal(got)
	}
	doc.Commands[1].CommandLine = "sample wrong"
	if got := CheckFeatures(doc, catalog); len(got) != 1 || got[0].Code != CodeFeature {
		t.Fatal(got)
	}
	doc.Commands = doc.Commands[:1]
	if got := CheckFeatures(doc, catalog); len(got) != 0 {
		t.Fatal(got)
	}
}
