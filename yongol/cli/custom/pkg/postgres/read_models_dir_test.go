//ff:func feature=postgres type=test control=sequence
//ff:what readModelsDir — feature 폴더 이름 순·파일 이름 순으로 읽고 배치 위반을 모으며, 읽지 못한 models 폴더는 MOP-001
package postgres

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReadModelsDir(t *testing.T) {
	dir := writeModelsTree(t, map[string]string{
		"post/posts.sql":  "SELECT 1;\n",
		"chat/posts.sql":  "SELECT 2;\n",
		"chat/rooms.sql":  "SELECT 3;\n",
		"users.sql":       "SELECT 4;\n",
		"post/deep/x.sql": "SELECT 5;\n",
		"README.md":       "# models\n",
	})
	srcs, diags := readModelsDir(dir)
	want := "posts.sql@chat rooms.sql@chat posts.sql@post " + schema.CodeQueryNestedDir + " " + schema.CodeQueryRootFile
	if got := entrySummary(srcs, diags); got != want {
		t.Errorf("models: %q, want %q", got, want)
	}

	missing := filepath.Join(dir, "none")
	srcs, diags = readModelsDir(missing)
	_, osErr := os.ReadDir(missing)
	wantDiag := filledDiag(diagnostic.Diagnostic{Pos: diagnostic.Pos{File: missing}, Code: schema.CodeQueryRead, Message: osErr.Error()})
	if srcs != nil || len(diags) != 1 || !diagnostic.Equal(diags[0], wantDiag) {
		t.Errorf("missing: %v %v", srcs, diags)
	}

	if srcs, diags := readModelsDir(t.TempDir()); srcs != nil || diags != nil {
		t.Errorf("empty: %v %v", srcs, diags)
	}
}
