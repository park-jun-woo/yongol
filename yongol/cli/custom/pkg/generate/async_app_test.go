//ff:func feature=generate type=test-helper control=sequence
//ff:what asyncApp — 시험용 app chat: testdata/async/asyncapi.yaml을 읽은 backendApp
package generate

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func asyncApp(t *testing.T) backendApp {
	t.Helper()
	doc, diags := asyncapi.ParseFile(filepath.Join("testdata", "async", "asyncapi.yaml"))
	if len(diags) != 0 {
		t.Fatal(diags)
	}
	return backendApp{Name: "chat", Pkg: "chat", App: &yongol.App{AsyncAPI: doc}}
}
