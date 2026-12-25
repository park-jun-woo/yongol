//ff:func feature=cli type=test control=sequence
//ff:what TestAuditCommand — audit 호출은 자기 이름으로 인자 오류와 거부를 알리고 검사한 명세를 요청한 파일에 쓴다
package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestAuditCommand(t *testing.T) {
	ctx := tangine.NewContext()
	command := tangine.InSpec{Name: "command", Value: "yongl audit"}
	err := InspectGeneration(ctx, tangine.Backing{command, tangine.InSpec{Name: "args", Value: []any{"specs"}}})
	if err == nil || !strings.Contains(err.Error(), CodeArguments) || !strings.Contains(err.Error(), "yongl audit: want two PATHs") {
		t.Errorf("arguments: %v", err)
	}
	err = RefuseGeneration(ctx, tangine.Backing{command, tangine.InSpec{Name: "checks", Value: int64(0)}, tangine.InSpec{Name: "lints", Value: int64(1)}})
	if err == nil || !strings.HasPrefix(err.Error(), "yongl audit: refused: 0 check and 1 lint") {
		t.Errorf("refusal: %v", err)
	}

	dir := writeTree(t, specsWith(map[string]string{"dbs/main/models/user/users.sql": ""}))
	root := writeTree(t, map[string]string{"main.go": "package main\n"})
	out := filepath.Join(t.TempDir(), "audit.json")
	args := tangine.InSpec{Name: "args", Value: []any{dir, root}}
	if err := InspectGeneration(ctx, tangine.Backing{command, args,
		tangine.OutSpec{Name: "checks", Path: []string{"checks"}},
		tangine.OutSpec{Name: "lints", Path: []string{"lints"}},
		tangine.OutSpec{Name: "project", Path: []string{"project"}},
	}); err != nil {
		t.Fatal(err)
	}
	project := tangine.InSpec{Name: "project", Path: []string{"project"}}
	err = Audit(ctx, tangine.Backing{project, args, tangine.InSpec{Name: "out", Value: ""}})
	if err == nil || !strings.Contains(err.Error(), "--out needs a file path") {
		t.Errorf("empty out: %v", err)
	}
	err = Audit(ctx, tangine.Backing{project, tangine.InSpec{Name: "args", Value: []any{dir + "2", root}}, tangine.InSpec{Name: "out", Value: out}})
	if err == nil || !strings.Contains(err.Error(), CodeArguments) {
		t.Errorf("mismatched source: %v", err)
	}
	if err := Audit(ctx, tangine.Backing{project, args, tangine.InSpec{Name: "out", Value: out}}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var got auditReport
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Service != "shop" || got.Version != "0.1.0" || len(got.Files) != 1 || got.Files[0].Path != "main.go" || len(got.Database) != 1 || got.Database[0].Tables[0].Name != "users" {
		t.Errorf("got %s", data)
	}
	if strings.Contains(string(data), dir) || strings.Contains(string(data), root) {
		t.Errorf("absolute path in %s", data)
	}
}
