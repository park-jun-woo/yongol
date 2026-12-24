//ff:func feature=postgres type=test control=sequence
//ff:what readFeatureDir — feature 폴더의 .sql을 이름 순으로 feature를 붙여 읽고 배치 위반을 모으며, 읽지 못한 폴더는 MOP-001
package postgres

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReadFeatureDir(t *testing.T) {
	dir := writeModelsTree(t, map[string]string{
		"post/b.sql":     "SELECT 2;\n",
		"post/a.sql":     "SELECT 1;\n",
		"post/old/c.sql": "SELECT 3;\n",
		"post/c.txt":     "x",
	})
	srcs, diags := readFeatureDir(filepath.Join(dir, "post"), "post")
	if got := entrySummary(srcs, diags); got != "a.sql@post b.sql@post "+schema.CodeQueryStrayFile+" "+schema.CodeQueryNestedDir {
		t.Errorf("post: %q", got)
	}

	// A folder that cannot be read: one MOP-001 at the folder, the OS error verbatim.
	missing := filepath.Join(dir, "none")
	srcs, diags = readFeatureDir(missing, "none")
	_, osErr := os.ReadDir(missing)
	want := filledDiag(diagnostic.Diagnostic{Pos: diagnostic.Pos{File: missing}, Code: schema.CodeQueryRead, Message: osErr.Error()})
	if srcs != nil || len(diags) != 1 || !diagnostic.Equal(diags[0], want) {
		t.Errorf("missing: %v %v", srcs, diags)
	}

	// An empty feature folder gives nothing.
	if srcs, diags := readFeatureDir(t.TempDir(), "empty"); srcs != nil || diags != nil {
		t.Errorf("empty: %v %v", srcs, diags)
	}
}
