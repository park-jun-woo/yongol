//ff:func feature=opencli type=test control=sequence
//ff:what CheckServer — 서버를 띄우는 업무에 이어진 명령이 어느 app에든 하나 있으면 통과, 업무만 있고 명령이 없으면 첫 계약에 OCTGV-002 하나
package opencli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestCheckServer(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "services", "run")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Serve.md"), []byte("# a\n\n## tangdown:주제\n- 이 문서는 `run` 의 `Serve` 이다\n\n## tangdown:참조\n- `서버` 는 `yongol/serve` 에서 참조한다\n\n## tangdown:업무\n- `Serve` 를 한다면\n  1. `서버`.`Run` 한다\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	serving, diags := tangdown.ParseDir(filepath.Dir(filepath.Dir(dir)), "ko")
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	docs := []*Document{{Path: "a/api/opencli.yaml", Commands: []Command{{OperationID: "Other"}}}, {Path: "b/api/opencli.yaml", Commands: []Command{{OperationID: "Serve"}}}}
	if got := CheckServer(docs, []*tangdown.Set{{}, serving}); len(got) != 0 {
		t.Error(got)
	}
	got := CheckServer(docs, []*tangdown.Set{serving, {}})
	if len(got) != 1 || got[0].Code != CodeServer || got[0].Pos.File != docs[0].Path || got[0].Advice == "" {
		t.Error(got)
	}
	if got := CheckServer(nil, nil); len(got) != 0 {
		t.Error(got)
	}
}
