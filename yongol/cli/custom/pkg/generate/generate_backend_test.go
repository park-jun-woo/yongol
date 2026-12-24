//ff:func feature=generate type=test control=iteration dimension=1
//ff:what generateBackend 시험 — app 두 개의 생성물 자리(app별 api·tangdown 패키지)와 go.mod, main의 app 라우트 그룹·호스트·역할, 단계마다 실패하면 그 오류
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerateBackend(t *testing.T) {
	fs, backend := backendFullstack(t)
	if err := generateBackend(&yongol.Fullstack{Manifest: fs.Manifest}, backend); err == nil {
		t.Error("no OpenAPI: want an error")
	}
	for _, tool := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not on PATH")
		}
	}
	if err := generateBackend(fs, backend); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"go.mod", "cmd/main.go", "internal/api/shop/server.gen.go", "internal/api/backoffice/server.gen.go",
		"internal/db/db.go", "internal/model/model.go", "internal/convert/convert.go",
		"internal/tangdown/shop/services/users.go", "internal/tangdown/shop/services/tangdown_helpers.go", "internal/tangdown/shop/services/account/GetMe.go",
		"internal/service/server.go", "internal/service/op_getme.go", "internal/service/op_login.go", "internal/service/op_listusers.go",
		"internal/middleware/strict.go", "internal/middleware/auth.go", "internal/middleware/rate_limit.go", "internal/middleware/host.go"} {
		if _, err := os.Stat(filepath.Join(backend, f)); err != nil {
			t.Error(err)
		}
	}
	if mod, _ := os.ReadFile(filepath.Join(backend, "go.mod")); !strings.Contains(string(mod), "github.com/tangine/tangcore/go v1.0.2") {
		t.Errorf("go.mod without tangdown:\n%s", mod)
	}
	if src, _ := os.ReadFile(filepath.Join(backend, "internal", "api", "backoffice", "server.gen.go")); !strings.Contains(string(src), "package backoffice") {
		t.Errorf("back-office api package:\n%.300s", src)
	}
	main, _ := os.ReadFile(filepath.Join(backend, "cmd", "main.go"))
	for _, s := range []string{
		`apibackoffice "example.com/be/internal/api/backoffice"`,
		`apishop "example.com/be/internal/api/shop"`,
		`g := r.Group("/admin")`,
		`g.Use(middleware.Hosts([]string{"admin.example.com"}))`,
		`middleware.AppRoles([]string{"admin"})`,
		`g := r.Group("")`,
	} {
		if !strings.Contains(string(main), s) {
			t.Errorf("main.go: want %q\n%s", s, main)
		}
	}
	if strings.Count(string(main), "middleware.Hosts(") != 1 || strings.Count(string(main), "middleware.AppRoles(") != 1 {
		t.Errorf("main.go: only back-office has a host and a roles check\n%s", main)
	}

	// Each step's failure, in pipeline order.
	fail := func(name string, mutate func(fs *yongol.Fullstack, backend string)) {
		t.Helper()
		fs, backend := backendFullstack(t)
		mutate(fs, backend)
		if err := generateBackend(fs, backend); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	block := func(rel string) func(*yongol.Fullstack, string) {
		return func(_ *yongol.Fullstack, backend string) {
			p := filepath.Join(backend, rel)
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte("x"), 0o644)
		}
	}
	fail("same Go package", func(fs *yongol.Fullstack, _ string) { fs.Apps["backoffice"] = fs.Apps["back-office"] })
	fail("go.mod", func(_ *yongol.Fullstack, backend string) { os.MkdirAll(filepath.Join(backend, "go.mod", "x"), 0o755) })
	fail("oapi-codegen", func(fs *yongol.Fullstack, _ string) {
		fs.Apps["shop"].OpenAPI.File = filepath.Join(fs.SpecsDir, "none.yaml")
	})
	fail("sqlc", func(fs *yongol.Fullstack, _ string) {
		os.WriteFile(filepath.Join(fs.SpecsDir, "dbs", "main", "sqlc.yaml"), []byte("version: \"2\"\n"), 0o644)
	})
	fail("several databases", func(fs *yongol.Fullstack, _ string) { fs.Databases["logs"] = &yongol.Database{Name: "logs"} })
	fail("convert", block("internal/convert"))
	fail("flows", func(fs *yongol.Fullstack, _ string) {
		fs.Apps["shop"].Services = &tangdown.Set{Docs: []*tangdown.Document{{Path: "x.md"}}}
	})
	fail("service", block("internal/service"))
	fail("rate limit", func(fs *yongol.Fullstack, _ string) {
		fs.Manifest.Manifest.Backend.RateLimit = map[string]*manifest.RateLimit{"Login": {Rate: 1, Period: "soon"}}
	})
	fail("middleware", block("internal/middleware"))
	fail("main", block("cmd"))
	// Last: the fake oapi-codegen stays on PATH.
	fail("server.gen.go", func(*yongol.Fullstack, string) {
		bin := writeTree(t, map[string]string{"oapi-codegen": "#!/bin/sh\nwhile [ $# -gt 0 ]; do if [ \"$1\" = \"-o\" ]; then printf 'package' > \"$2\"; fi; shift; done\n"})
		os.Chmod(filepath.Join(bin, "oapi-codegen"), 0o755)
		t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	})
}
