//ff:func feature=generate type=test control=sequence
//ff:what generateFlows 시험 — 문서 없음, app 폴더 아래 업무 함수 자리·트랜잭션·tangdown 런타임, 상대 경로·생성 실패는 오류
package generate

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

func TestGenerateFlows(t *testing.T) {
	never := func(*ast.Document, ast.Endpoint) bool { return false }
	if flows, needs, err := generateFlows(nil, "s", "b", "m", "shop", never); len(flows) != 0 || needs || err != nil {
		t.Errorf("no documents: %v, %v, %v", flows, needs, err)
	}
	specs, set := tangdownSpecs(t, nil)
	backend := writeTree(t, map[string]string{"go.mod": "module m\n"})
	always := func(doc *ast.Document, ep ast.Endpoint) bool { return ep.Name == "GetMe" }
	flows, needs, err := generateFlows(set, filepath.Join(specs, "services"), backend, "m", "shop", always)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]flowRef{"GetMe": {Import: "m/internal/tangdown/shop/services/account", Alias: "flowGetMe", Func: "GetMe", Tx: true}}
	if !reflect.DeepEqual(flows, want) || !needs {
		t.Errorf("got %+v, tangdown runtime %v", flows, needs)
	}
	if _, err := os.Stat(filepath.Join(backend, "internal", "tangdown", "shop", "services", "account", "GetMe.go")); err != nil {
		t.Error(err)
	}
	// The checker host is in tangcore even if no workflow imports the runtime.
	source := "## tangdown:주제\n- 이 문서는 `tool` 의 `Inspect` 이다\n\n## tangdown:참조\n- `host` 는 `tangdown/check` 에서 참조한다\n\n## tangdown:업무\n- `Inspect` 를 한다면\n  1. {path: 맥락[\"request\"][\"path\"]} 로 `host`.`InspectPath` 한다\n"
	root := writeTree(t, map[string]string{"services/tool/Inspect.md": source})
	checker, ds := tangdown.ParseDir(root, "ko")
	if len(ds) > 0 {
		t.Fatal(ds)
	}
	_, required, err := generateFlows(checker, filepath.Join(root, "services"), backend, "m", "shop", never)
	if err != nil || !required {
		t.Fatalf("checker needs tangcore: %v, %v", required, err)
	}
	code, err := os.ReadFile(filepath.Join(backend, "internal", "tangdown", "shop", "services", "tool", "Inspect.go"))
	if err != nil || !strings.Contains(string(code), "github.com/tangine/tangcore/go/pkg/check") {
		t.Fatalf("%s: %v", code, err)
	}
	rel := &tangdown.Set{Docs: []*tangdown.Document{{Path: "services/x.md"}}}
	if _, _, err := generateFlows(rel, filepath.Join(specs, "services"), backend, "m", "shop", never); err == nil {
		t.Error("relative document path: want an error")
	}
	if _, _, err := generateFlows(set, filepath.Join(specs, "services"), filepath.Join(backend, "go.mod"), "m", "shop", never); err == nil {
		t.Error("backend under a file: want an error")
	}
}
