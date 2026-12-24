//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what modelsEntry — models 바로 아래: 폴더는 feature 폴더로 읽고(이름이 feature), 숨김·.md는 무시, .sql은 MOP-010, 다른 파일은 MOP-012
package postgres

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestModelsEntry(t *testing.T) {
	dir := writeModelsTree(t, map[string]string{
		"post/posts.sql": "SELECT 1;\n",
		".hidden/x.sql":  "SELECT 1;\n",
		".gitkeep":       "",
		"README.md":      "# models\n",
		"users.sql":      "SELECT 1;\n",
		"sqlc.yaml":      "version: 2\n",
	})
	want := map[string]string{
		"post":      "posts.sql@post",
		".hidden":   "",
		".gitkeep":  "",
		"README.md": "",
		"users.sql": schema.CodeQueryRootFile,
		"sqlc.yaml": schema.CodeQueryStrayFile,
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(want) {
		t.Fatalf("ReadDir: %d entries, err %v", len(entries), err)
	}
	for _, e := range entries {
		srcs, diags := modelsEntry(dir, e)
		if got := entrySummary(srcs, diags); got != want[e.Name()] {
			t.Errorf("%s: %q, want %q", e.Name(), got, want[e.Name()])
		}
	}

	// The root-file diagnostic says where the file belongs.
	_, diags := modelsEntry(dir, entries[len(entries)-1])
	want0 := filledDiag(diagnostic.Diagnostic{Pos: diagnostic.Pos{File: filepath.Join(dir, "users.sql")}, Code: schema.CodeQueryRootFile, Message: "query file users.sql sits directly in the models folder; it belongs in models/<featureId>/users.sql"})
	if len(diags) != 1 || !diagnostic.Equal(diags[0], want0) {
		t.Errorf("users.sql: %v", diags)
	}
}
