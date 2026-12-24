//ff:func feature=cli type=test control=sequence
//ff:what TestInspectGenerationBlocked — 경고만 있는 입력도 쓰기 단계에 넘기지 않는다
package cli

import (
	"github.com/tangine/tangine/go/pkg/tangine"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectGenerationBlocked(t *testing.T) {
	ctx := tangine.NewContext()
	dir := writeTree(t, specsWith(map[string]string{
		"dbs/main/models/user/users.sql": "",
		"shop/features.yaml":             strings.Replace(goodFeatures, "features:", "tables:\n  users:\n    name: 사용자\nfeatures:", 1),
	}))
	out := filepath.Join(t.TempDir(), "out")
	ctx.Set("project", "stale")
	b := tangine.Backing{
		tangine.InSpec{Name: "args", Value: []any{dir, out}},
		tangine.OutSpec{Name: "project", Path: []string{"project"}},
		tangine.OutSpec{Name: "checks", Path: []string{"checks"}},
		tangine.OutSpec{Name: "lints", Path: []string{"lints"}},
	}
	if err := InspectGeneration(ctx, b); err != nil {
		t.Fatal(err)
	}
	if fs, _ := ctx.Get("project"); fs != nil {
		t.Fatal("inspection retained a writable project")
	}
	if checks, _ := ctx.Get("checks"); checks != int64(0) {
		t.Fatalf("checks %v", checks)
	}
	if lints, _ := ctx.Get("lints"); lints != int64(1) {
		t.Fatalf("lints %v", lints)
	}
}
