//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 복합 생성 — 명령 진입점(app마다)·HTTP 산출물·internal/serve가 함께 나오고 cmd/main.go는 없다. 서버를 띄우는 업무는 트랜잭션을 열지 않고, 만든 모듈이 빌드된다
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestGenerateMixed(t *testing.T) {
	for _, tool := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not on PATH")
		}
	}
	fs, backend := mixedFullstack(t)
	arts := filepath.Dir(backend)
	if err := Generate(fs, arts); err != nil {
		t.Fatal(err)
	}
	got := readTree(t, arts)
	for name, wants := range map[string][]string{
		"backend/go.mod": {"github.com/spf13/cobra ", "github.com/oapi-codegen/runtime ", "github.com/getkin/kin-openapi "},
		"backend/internal/api/shop/server.gen.go":       nil,
		"backend/internal/api/backoffice/server.gen.go": nil,
		"backend/internal/service/op_getme.go":          nil,
		"backend/internal/service/sub_toolsonpaid.go":   {"model.Tx("},
		"backend/internal/middleware/auth.go":           {`c.Set("current-claim", claims)`},
		"backend/internal/middleware/host.go":           nil,
		"tests/shop/smoke.hurl":                         nil,
		"backend/internal/serve/serve.go": {
			"apishop.StrictServerInterface", "apibackoffice.StrictServerInterface", "ToolsOnPaid(ctx context.Context, msg []byte) error",
			`queue.Subscribe("paid", server.ToolsOnPaid)`, "syscall.SIGTERM", "srv.Shutdown(deadline)", "auth.Configure(",
		},
		"backend/internal/serve/http.go": {
			`g := r.Group("/admin")`, `middleware.Hosts([]string{"admin.example.com"})`, `middleware.AppRoles([]string{"admin"})`, "middleware.RateLimit()", "cors.New(", "func limitBody(",
		},
		"backend/internal/serve/validate_request.go": {"package serve"},
		"backend/cmd/tools/main.go": {
			"flow:  flowServe.Serve, tx: false", "serve.Init(&handlers.Server{})", "os.Interrupt, syscall.SIGTERM", "auth.Configure(", `RuntimeParams["yongol.session_ttl"]`,
		},
		"backend/cmd/shop/main.go": {"flowGetMe.GetMe", "os.Interrupt, syscall.SIGTERM", "auth.Configure("},
	} {
		src, ok := got[name]
		if !ok || slices.ContainsFunc(wants, func(want string) bool { return !strings.Contains(src, want) }) {
			t.Errorf("%s: want %q in\n%s", name, wants, src)
		}
	}
	for _, name := range []string{"backend/cmd/main.go", "backend/cmd/validate_request.go", "backend/internal/api/tools/server.gen.go", "tests/tools/smoke.hurl"} {
		if got[name] != "" {
			t.Errorf("unexpected %s", name)
		}
	}
	for _, name := range []string{"backend/internal/middleware/auth.go", "backend/internal/serve/serve.go", "backend/internal/serve/http.go"} {
		if strings.Contains(got[name], `/internal/service"`) {
			t.Errorf("%s imports the operations: a flow they import calls internal/serve", name)
		}
	}
	if strings.Contains(got["backend/cmd/shop/main.go"], "internal/serve") {
		t.Error("shop runs no server, but its command links it")
	}
	// The registry TANGDOWN is checked against (yongol/serve) is the generated
	// one. The findings are of the rules for user code (no I/O), not for it.
	pkgs, _ := custom.ParseDir(filepath.Join(backend, "internal", "serve"))
	if len(pkgs) != 1 || len(pkgs[0].Funcs) != 1 || pkgs[0].Funcs[0].Name != "Run" || pkgs[0].Funcs[0].Kind != custom.KindDo || !pkgs[0].Funcs[0].UsageKnown {
		t.Errorf("Funcs of internal/serve: %+v", pkgs)
	}
	if testing.Short() {
		return
	}
	build := exec.Command("go", "build", "-mod=mod", "./...")
	build.Dir = backend
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
}
