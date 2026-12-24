//ff:func feature=cli type=test control=sequence
//ff:what TestInspectGeneration — 검사 결과를 입력과 묶어 산출물을 쓰기 전에 판단한다
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestInspectGeneration(t *testing.T) {
	ctx := tangine.NewContext()
	dir := writeTree(t, specsWith(map[string]string{"dbs/main/models/user/users.sql": ""}))
	out := filepath.Join(t.TempDir(), "output")
	b := tangine.Backing{
		tangine.InSpec{Name: "args", Value: []any{dir, out}},
		tangine.OutSpec{Name: "checks", Path: []string{"checks"}},
		tangine.OutSpec{Name: "lints", Path: []string{"lints"}},
		tangine.OutSpec{Name: "project", Path: []string{"project"}},
	}
	if err := InspectGeneration(ctx, b); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("inspection populated artifacts")
	}
	if count, _ := ctx.Get("checks"); count != int64(0) {
		t.Fatalf("checks %v", count)
	}
	if count, _ := ctx.Get("lints"); count != int64(0) {
		t.Fatalf("lints %v", count)
	}
	if fs, _ := ctx.Get("project"); fs == nil {
		t.Fatal("missing project")
	}
	err := Generate(ctx, tangine.Backing{
		tangine.InSpec{Name: "args", Value: []any{dir + "2", out}},
		tangine.InSpec{Name: "project", Path: []string{"project"}},
	})
	if err == nil || !strings.Contains(err.Error(), CodeArguments) {
		t.Errorf("mismatched source %v", err)
	}
	err = RefuseGeneration(ctx, tangine.Backing{
		tangine.InSpec{Name: "checks", Value: int64(0)},
		tangine.InSpec{Name: "lints", Value: int64(1)},
	})
	if err == nil || !strings.Contains(err.Error(), "0 check and 1 lint") {
		t.Errorf("lint refusal %v", err)
	}
}
