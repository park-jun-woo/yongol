//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestGenerateDiagnostics — HTTP 업무마다 독립된 목록을 주입하고 앱 매뉴얼은 선언 순서대로 만든다.
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerateDiagnostics(t *testing.T) {
	arts := t.TempDir()
	app := backendApp{
		Name: "shop", Pkg: "shop", App: &yongol.App{},
		Ops:   []apiOp{{Name: "List"}, {Name: "Get"}, {Name: "Ping"}},
		Flows: map[string]flowRef{},
	}
	if err := generateDiagnostics(app, arts); err != nil {
		t.Fatal(err)
	}
	manual := filepath.Join(arts, "shop-manual.md")
	if _, err := os.Stat(manual); !os.IsNotExist(err) {
		t.Fatalf("unexpected manual without diagnostics: %v", err)
	}
	ops := []features.Op{
		{OperationID: "List", Path: "GET /list", Diagnostics: []features.DiagnosticEntry{{Code: "B1", Severity: "WARNING", Summary: "List issue", Message: "list message", Explain: "## Notes"}}},
		{OperationID: "Get", Path: "GET /item", Diagnostics: []features.DiagnosticEntry{{Code: "A1", Severity: "ERROR", Summary: "Item issue", Message: "item message"}}},
		{OperationID: "Ping", Path: "GET /ping"},
	}
	app.App.Features = &features.Document{Features: []features.Feature{{Ops: ops}}}
	if err := generateDiagnostics(app, arts); err == nil {
		t.Fatal("operation without TANGDOWN flow")
	}
	for _, op := range ops {
		app.Flows[op.OperationID] = flowRef{Import: "m/internal/tangdown/shop", Alias: "shop", Func: op.OperationID}
	}
	if err := generateDiagnostics(app, arts); err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(manual)
	if err != nil {
		t.Fatal(err)
	}
	first, second := strings.Index(string(md), "## GET /list"), strings.Index(string(md), "## GET /item")
	if first < 0 || second <= first || strings.Contains(string(md), "GET /ping") || ops[0].Diagnostics[0].Explain != "## Notes" {
		t.Fatalf("invalid manual or mutated input: %s", md)
	}
	backend := filepath.Join(arts, "backend")
	if err := generateService(backend, "m", []backendApp{app}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, want, exclude string }{
		{"list", "list message", "item message"},
		{"get", "item message", "list message"},
		{"ping", "shop.Ping", "catalog"},
	} {
		src, err := os.ReadFile(filepath.Join(backend, "internal", "service", "op_"+tc.name+".go"))
		if err != nil || !strings.Contains(string(src), tc.want) || strings.Contains(string(src), tc.exclude) {
			t.Errorf("%s: %v %s", tc.name, err, src)
		}
	}
}
