//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what featureEntry — feature 폴더 안: .sql은 feature를 붙여 읽고, 숨김·.md는 무시, 하위 폴더 MOP-011, 다른 파일 MOP-012, 읽지 못한 .sql은 MOP-001
package postgres

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestFeatureEntry(t *testing.T) {
	dir := writeModelsTree(t, map[string]string{
		"posts.sql":  "-- name: PostGet :one\nSELECT 1;\n",
		".gitkeep":   "",
		".x.sql":     "SELECT 1;\n",
		"README.md":  "# notes\n",
		"sub/":       "",
		"posts.SQL":  "SELECT 1;\n",
		"notes.txt":  "x",
		"broken.sql": "->gone.sql",
	})
	want := map[string]string{
		"posts.sql":  "posts.sql@post",
		".gitkeep":   "",
		".x.sql":     "",
		"README.md":  "",
		"sub":        schema.CodeQueryNestedDir,
		"posts.SQL":  schema.CodeQueryStrayFile,
		"notes.txt":  schema.CodeQueryStrayFile,
		"broken.sql": schema.CodeQueryRead,
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != len(want) {
		t.Fatalf("ReadDir: %d entries, err %v", len(entries), err)
	}
	for _, e := range entries {
		srcs, diags := featureEntry(dir, "post", e)
		if got := entrySummary(srcs, diags); got != want[e.Name()] {
			t.Errorf("%s: %q, want %q", e.Name(), got, want[e.Name()])
		}
	}

	// The read file keeps its content and path; the folder diagnostic names
	// the folder and says where query files go.
	srcs, _ := featureEntry(dir, "post", entries[len(entries)-2])
	if len(srcs) != 1 || srcs[0].path != filepath.Join(dir, "posts.sql") || string(srcs[0].src) != "-- name: PostGet :one\nSELECT 1;\n" {
		t.Errorf("posts.sql: %+v", srcs)
	}
	_, diags := featureEntry(dir, "post", entries[len(entries)-1])
	want0 := filledDiag(diagnostic.Diagnostic{Pos: diagnostic.Pos{File: filepath.Join(dir, "sub")}, Code: schema.CodeQueryNestedDir, Message: "folder sub inside models/post/ is not read; query files go directly in models/post/"})
	if len(diags) != 1 || !diagnostic.Equal(diags[0], want0) {
		t.Errorf("sub: %v", diags)
	}
}
