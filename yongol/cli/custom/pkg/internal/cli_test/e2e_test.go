//ff:func feature=cli type=test control=iteration dimension=1
//ff:what 끝에서 끝 — 각 SSOT의 testdata(정상)와 위반 입력(app 폴더 web/에 둔 것)에 yongl check를 돌려 마지막 요약 줄·첫 코드·종료 코드를 확인한다
package cli_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestE2E(t *testing.T) {
	bad := writeTree(t, map[string]string{
		"web/features.yaml":                        "tables: {}\nfeatures: []\n",
		"manifest.yaml":                            "apiVersion: yongol/v1\nkind: Project\nmetadata: {name: x}\nbackend: {module: m, auth: {type: none}, tangdown: ko}\n",
		"web/tests/a.hurl":                         goodHurl,
		"web/tests/sub/b.hurl":                     "GET\n",
		"web/style.css":                            "@import \"tailwindcss\";\n@theme { --colour-x: red; }\n",
		"web/frontend/index.html":                  "<main><blink></blink></main>\n",
		"web/api/openapi.yaml":                     "openapi: 3.1.0\ninfo: {title: x, version: '1'}\npaths: {}\nx-yongol-nope: 1\n",
		"web/services/posts.md":                    "# posts\n",
		"dbs/main/users.sql":                       goodDDL + "CREATE INDEX ON nope (id);\n",
		"dbs/main/models/user/users.sql":           goodModels + "-- name: GetUser :one\nSELECT 1;\n",
		"ok/web/tests/a.hurl":                      goodHurl,
		"ok/web/api/openapi.yaml":                  goodOpenAPI,
		"ok/dbs/main/users.sql":                    goodDDL,
		"ok/dbs/main/models/user/users.sql":        goodModels,
		"ok/manifest.yaml":                         goodBrandManifest,
		"ok/brand/logo.png":                        goodLogo,
		"ok/web/style.css":                         "@import \"tailwindcss\";\n@theme {\n  --color-*: initial;\n  --color-white: #fff;\n  --color-black: #000;\n}\n",
		"ok/web/frontend/index.html":               goodFrontend["index.html"],
		"ok/web/frontend/components/greeting.yaml": goodFrontend["components/greeting.yaml"],
		"ok/web/frontend/components/greeting.tsx":  goodFrontend["components/greeting.tsx"],
	})
	lone := writeTree(t, map[string]string{"web/services/health/Health.md": goodHealth}) // no manifest above the app folder
	for _, c := range []struct {
		args []string
		code int
		last string // last line of stdout
		has  string // a code that must appear, "" for none
	}{
		{[]string{"features", "check", featuresTestdata}, exitOK, "check 0, lint 8", "FTL-004"},
		{[]string{"features", "check", bad}, exitCheck, "check 1, lint 0", "FTV-013"},
		{[]string{"manifest", "check", filepath.Join(bad, "ok")}, exitOK, "check 0, lint 0", ""},
		{[]string{"manifest", "check", bad}, exitCheck, "", "MFV-"},
		{[]string{"hurl", "check", filepath.Join(bad, "ok", "web", "tests")}, exitOK, "check 0, lint 0", ""},
		{[]string{"hurl", "check", filepath.Join(bad, "web", "tests")}, exitCheck, "check 1, lint 0", "HUP-002"},
		{[]string{"style", "check", filepath.Join(bad, "ok")}, exitOK, "check 0, lint 1", "CSL-007"},
		{[]string{"style", "check", filepath.Join(bad, "web", "style.css")}, exitCheck, "", "CSV-002"},
		{[]string{"stml", "check", filepath.Join(bad, "ok", "web", "frontend")}, exitOK, "check 0, lint 0", ""},
		{[]string{"stml", "check", filepath.Join(bad, "web", "frontend")}, exitCheck, "check 1, lint 0", "STP-003"},
		{[]string{"openapi", "check", filepath.Join(bad, "ok")}, exitOK, "check 0, lint 0", ""},
		{[]string{"openapi", "check", bad}, exitCheck, "check 1, lint 0", "OAV-002"},
		{[]string{"tangdown", "check", tangdownAppSpecs(t, tangdownGozhip, "admin")}, exitOK, "check 0, lint 0", ""},
		{[]string{"tangdown", "check", tangdownAppSpecs(t, tangdownGozhipEn, "admin")}, exitOK, "check 0, lint 0", ""},
		{[]string{"tangdown", "check", filepath.Join(bad, "web", "services")}, exitCheck, "check 1, lint 0", "YGP-003"},
		{[]string{"tangdown", "check", filepath.Join(lone, "web", "services")}, exitCheck, "check 1, lint 0", "MFP-001"},
		{[]string{"ddl", "check", filepath.Join(bad, "ok", "dbs", "main")}, exitOK, "check 0, lint 0", ""},
		{[]string{"ddl", "check", filepath.Join(bad, "ok")}, exitOK, "check 0, lint 0", ""},
		{[]string{"ddl", "check", filepath.Join(bad, "dbs", "main")}, exitCheck, "check 1, lint 0", "PGV-001"},
		{[]string{"ddl", "check", bad}, exitCheck, "check 1, lint 0", "PGV-001"},
		{[]string{"models", "check", filepath.Join(bad, "ok", "dbs", "main", "models")}, exitOK, "check 0, lint 0", ""},
		{[]string{"models", "check", filepath.Join(bad, "ok")}, exitOK, "check 0, lint 0", ""},
		{[]string{"models", "check", filepath.Join(bad, "dbs", "main", "models")}, exitCheck, "check 1, lint 0", "MOV-001"},
		{[]string{"models", "check", bad}, exitCheck, "check 1, lint 0", "MOV-001"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(t, c.args, &stdout, &stderr)
		lines := strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n")
		last := lines[len(lines)-1]
		if code != c.code || c.last != "" && last != c.last || !strings.Contains(stdout.String(), c.has) || stderr.Len() != 0 {
			t.Errorf("%v: exit %d\n%s%s", c.args, code, stdout.String(), stderr.String())
		}
	}
}
