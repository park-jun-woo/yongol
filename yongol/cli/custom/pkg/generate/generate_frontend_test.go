//ff:func feature=generate type=test control=sequence
//ff:what generateFrontend 시험 — 프런트엔드가 꺼졌으면 아무것도 쓰지 않고, 켜졌으면 사이트가 있는 app마다(하나여도) arts/frontend/<app>에 React 앱(OpenAPI·그 app의 style.css 원문, 브랜드 public/ 파일, head 포함)을 쓰며, frontend.packages는 package.json dependencies에 들어가며, 로고가 없으면 오류
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerateFrontend(t *testing.T) {
	api := "openapi: 3.1.0\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      operationId: A\n      responses:\n        \"204\": {description: ok}\n"
	specs := writeTree(t, map[string]string{
		"shop/api/openapi.yaml":                  api,
		"shop/style.css":                         "@import \"tailwindcss\";\n",
		"admin/style.css":                        "/* admin */\n",
		"shop/frontend/index.html":               "<main data-route=\"/\">\n  <section data-component=\"greeting\" data-in='{name: ctx[\"query\"][\"name\"]}'></section>\n</main>\n",
		"shop/frontend/components/greeting.yaml": "props:\n  name: {type: string}\n",
		"shop/frontend/components/greeting.tsx":  "export function Greeting() { return null }\n",
		"brand/logo.png":                         logoPNG(64, 64),
	})
	site, diags := stml.ParseDir(filepath.Join(specs, "shop", "frontend"))
	if len(diags) != 0 {
		t.Fatalf("stml: %v", diags)
	}
	doc := &openapi.Document{File: filepath.Join(specs, "shop/api/openapi.yaml"), T: loadOpenAPI(t, api)}
	styleOf := func(app string) *style.Set {
		return &style.Set{Shared: &style.Sheet{File: filepath.Join(specs, app, "style.css")}}
	}
	on, off := true, false
	m := &manifest.Manifest{Metadata: manifest.Metadata{Name: "blog", Logo: "brand/logo.png"}, Frontend: &manifest.Frontend{Enabled: &on, Auth: &manifest.FrontendAuth{TokenField: "access_token", Store: "memory"}, Packages: map[string]string{"uqr": "^0.1.2"}}}
	fs := &yongol.Fullstack{
		SpecsDir: specs,
		Manifest: &manifest.Document{Manifest: m},
		Apps: map[string]*yongol.App{
			"shop":  {Frontend: site, OpenAPI: doc, Style: styleOf("shop")},
			"admin": {Frontend: site, OpenAPI: doc, Style: styleOf("admin")},
			"api":   {OpenAPI: doc},
		},
	}
	arts := t.TempDir()
	if err := generateFrontend(fs, arts); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"frontend/shop/openapi.yaml", "frontend/shop/src/style.css", "frontend/shop/src/router.tsx", "frontend/admin/src/router.tsx", "frontend/shop/public/og-image.png", "frontend/shop/public/logo.png", "frontend/admin/public/site.webmanifest", "frontend/admin/public/favicon.ico"} {
		if _, err := os.Stat(filepath.Join(arts, f)); err != nil {
			t.Error(err)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(arts, "frontend/shop/openapi.yaml")); string(got) != api {
		t.Errorf("openapi.yaml: %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(arts, "frontend/admin/src/style.css")); string(got) != "/* admin */\n" {
		t.Errorf("admin style.css (the app's own): %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(arts, "frontend/shop/index.html")); !strings.Contains(string(got), `<meta property="og:image" content="/og-image.png" />`) {
		t.Errorf("index.html head:\n%s", got)
	}
	if got, _ := os.ReadFile(filepath.Join(arts, "frontend/admin/package.json")); !strings.Contains(string(got), `"react-router": "^7.18.7",
    "uqr": "^0.1.2"
  },`) {
		t.Errorf("package.json dependencies (frontend.packages):\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(arts, "frontend/api")); !os.IsNotExist(err) {
		t.Errorf("app without a site: %v", err)
	}
	if _, err := os.Stat(filepath.Join(arts, "frontend/src")); !os.IsNotExist(err) {
		t.Errorf("nothing at the frontend root: %v", err)
	}

	// One app still goes to frontend/<app>.
	m.Backend.ControllerList = []string{"opencli", "openapi"}
	one := t.TempDir()
	only := &yongol.Fullstack{SpecsDir: specs, Manifest: fs.Manifest, Apps: map[string]*yongol.App{"shop": fs.Apps["shop"]}}
	if err := generateFrontend(only, one); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(one, "frontend/shop/src/router.tsx")); err != nil {
		t.Errorf("one app: %v", err)
	}

	m.Frontend.Enabled = &off
	empty := t.TempDir()
	if err := generateFrontend(fs, empty); err != nil {
		t.Fatal(err)
	}
	if ents, _ := os.ReadDir(empty); len(ents) != 0 {
		t.Errorf("frontend off: %v", ents)
	}
	m.Frontend.Enabled = &on
	m.Metadata.Logo = ""
	if err := generateFrontend(fs, t.TempDir()); err == nil {
		t.Error("no logo: want an error")
	}
	m.Metadata.Logo = "brand/logo.png"
	m.Metadata.Name = ""
	if err := generateFrontend(fs, t.TempDir()); err == nil {
		t.Error("no package name: want the react error")
	}
}
