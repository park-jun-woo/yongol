//ff:func feature=cli type=test control=iteration dimension=1
//ff:what 앱의 Go 함수는 루트 모듈 없이도 두 컨트롤러에서 검사되고 생성 모듈의 pkg로 연결된다
package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/generate"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestAppHosts(t *testing.T) {
	const host = `package probe
import (
    "github.com/tangine/tangine/go/pkg/tangine"
    "example.com/generated/pkg/support"
)
func IsNotEmpty(ctx tangine.Context, backing tangine.Backing) (float64, any) {
    return support.Result, nil
}
var Funcs = tangine.Registry{"IsNotEmpty": {Fn: IsNotEmpty, Usage: "in:\n  value: any\n"}}
`
	const manifest = `apiVersion: yongol/v1
kind: Project
metadata: {name: shop, version: '0.1.0'}
roles: []
backend:
  module: example.com/generated
  tangdown: ko
frontend: {enabled: false}
`
	for _, controller := range []string{"opencli", "openapi"} {
		t.Run(controller, func(t *testing.T) {
			files := map[string]string{
				"manifest.yaml":                       strings.Replace(manifest, "backend:", "backend:\n  controller: "+controller, 1),
				"shop/features.yaml":                  strings.Split(goodFeatures, "  - id: auth")[0],
				"shop/services/health/Health.md":      strings.Replace(goodHealth, "tangstd/expression", "consumer/pkg/probe", 1),
				"shop/custom/pkg/probe/probe.go":      host,
				"shop/custom/pkg/probe/probe_test.go": "package probe\n",
				"shop/custom/pkg/probe/private.txt":   "not a Go source",
				"shop/custom/pkg/support/result.go":   "package support\nconst Result=1\n",
			}
			if controller == "opencli" {
				files["shop/api/opencli.yaml"] = "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Shop, binary: shop, version: 1.0.0}\ncommands:\n  shop health: {kind: action}\n"
				files["shop/features.yaml"] = strings.Replace(files["shop/features.yaml"], "GET /health", "shop health", 1)
			} else {
				files = specsWith(files)
				files["manifest.yaml"] = strings.Replace(offFrontendManifest, "github.com/acme/shop", "example.com/generated", 1)
				files["shop/features.yaml"] = goodFeatures
			}
			project := yongol.ParseAll(writeTree(t, files))
			if ds := checkAll(project, ""); !diagnostic.Generable(ds) {
				t.Fatalf("check: %v", ds)
			}
			if len(project.Custom) != 2 || project.HostModules["example.com/generated"] != "" {
				t.Fatalf("unexpected hosts: %v %v", project.Custom, project.HostModules)
			}
			files["shop/services/health/Health.md"] = strings.Replace(files["shop/services/health/Health.md"], "IsNotEmpty", "Absent", 1)
			if ds := checkAll(yongol.ParseAll(writeTree(t, files)), ""); !strings.Contains(codesText(ds), tangdown.CodeFuncs) {
				t.Fatalf("unregistered reference: %v", ds)
			}
			if controller == "openapi" {
				if _, err := exec.LookPath("oapi-codegen"); err != nil {
					t.Skip(err)
				}
			}
			arts := t.TempDir()
			if err := generate.Generate(project, arts); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(arts, "backend")
			for _, file := range []string{"pkg/probe/probe.go", "pkg/probe/probe_test.go", "pkg/support/result.go"} {
				b, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil || string(b) != files["shop/custom/"+file] {
					t.Fatalf("%s: %v", file, err)
				}
			}
			if _, err := os.Stat(filepath.Join(dir, "pkg/probe/private.txt")); !os.IsNotExist(err) {
				t.Fatal("non-Go file was copied")
			}
			b, err := os.ReadFile(filepath.Join(dir, "internal/tangdown/shop/services/health/Health.go"))
			if err != nil || !strings.Contains(string(b), "example.com/generated/pkg/probe") {
				t.Fatalf("import: %v %s", err, b)
			}
			if !testing.Short() {
				cmd := exec.Command("go", "build", "-mod=mod", "./internal/tangdown/shop/services/health")
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GOWORK=off")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("build: %v %s", err, out)
				}
			}
		})
	}
}
