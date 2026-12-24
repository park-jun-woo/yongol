//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what mixedFullstack — backendFullstack을 복합으로 바꾼 Fullstack: shop은 두 계약, tools는 서버를 띄우는 명령과 구독, back-office는 OpenAPI만
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// mixedFullstack is backendFullstack with both contracts: shop also has
// the command `shop me` of its operation GetMe, and the new app tools has
// commands only: `tools serve` writes a row and runs the servers. tools
// subscribes to a topic.
func mixedFullstack(t *testing.T) (*yongol.Fullstack, string) {
	t.Helper()
	fs, backend := backendFullstack(t)
	see := "\n## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n- `서버` 는 `yongol/serve` 에서 참조한다\n\n## tangdown:업무\n"
	files := writeTree(t, map[string]string{
		"shop/api/opencli.yaml":        "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Shop, binary: shop, version: 1.0.0}\ncommands:\n  shop me: {kind: action, x-tangdown: GetMe}\n",
		"tools/api/opencli.yaml":       "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Tools, binary: tools, version: 1.0.0}\ncommands:\n  tools serve: {kind: action}\n",
		"tools/tests/smoke.hurl":       "GET {{host}}/none\n",
		"shop/tests/smoke.hurl":        "GET {{host}}/me\n",
		"tools/services/run/Serve.md":  "# 서버\n\n## tangdown:주제\n- 이 문서는 `run` 의 `Serve` 이다\n" + see + "- `Serve` 를 한다면\n  1. {id: 1, email: \"a\"} 로 `모델`.`UserCreate` 한다\n  2. `서버`.`Run` 한다\n",
		"tools/services/run/OnPaid.md": "# 결제됨\n\n## tangdown:주제\n- 이 문서는 `run` 의 `OnPaid` 이다\n" + strings.Replace(see, "- `서버` 는 `yongol/serve` 에서 참조한다\n", "", 1) + "- `OnPaid` 를 한다면\n  1. {id: 맥락[\"message\"][\"id\"], email: \"b\"} 로 `모델`.`UserCreate` 한다\n",
	})
	if err := os.CopyFS(fs.SpecsDir, os.DirFS(files)); err != nil {
		t.Fatal(err)
	}
	set, diags := tangdown.ParseDir(filepath.Join(fs.SpecsDir, "tools"), "ko")
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	fs.Databases["main"].Queries = []schema.Query{{Name: "UserCreate", Stmt: schema.QueryStmt{Kind: schema.StmtInsert}}}
	fs.Apps["tools"] = &yongol.App{Services: set, Features: &features.Document{Features: []features.Feature{{Topics: []features.Topic{{Topic: "paid", Handle: "OnPaid"}}}}}}
	for _, app := range []string{"shop", "tools"} {
		doc, diags := opencli.ParseFile(filepath.Join(fs.SpecsDir, app, "api", "opencli.yaml"))
		if len(diags) > 0 {
			t.Fatal(diags)
		}
		fs.Apps[app].OpenCLI = doc
	}
	fs.Manifest.Manifest.Backend.ControllerList = []string{"openapi", "opencli"}
	return fs, backend
}
