//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestMixedContracts — 여러 계약의 프로젝트: 한 app에 둘, 두 app에 하나씩, 여러 문의 op, 빠진 계약과 어긋난 path의 진단, 서버를 띄우는 명령(OCTGV-002, 다른 업무를 거쳐도 된다), 계약이 하나면 yongol/serve가 없음(YGV-034), 단독 검사, 계약 하나인 프로젝트는 그대로
package cli_test

import (
	"bytes"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMixedContracts(t *testing.T) {
	const (
		contract = "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Shop, binary: shop, version: \"1.0.0\"}\ncommands:\n  shop sign-in: {kind: action, x-tangdown: Login}\n  shop rebuild: {kind: action, x-tangdown: Rebuild}\n"
		rebuild  = "  - id: index\n    name: 색인\n    desc: 색인을 만든다\n    ops:\n      - {op: Rebuild, path: shop rebuild, desc: 색인을 다시 만든다}\n"
	)
	const serve = "  2. `서버`.`Run` 한다\n"
	health := strings.NewReplacer("`health` 의 `Health`", "`index` 의 `Rebuild`", "`Health` 를", "`Rebuild` 를").Replace(goodHealth)
	// Rebuild also starts the servers.
	service := strings.Replace(health, "## tangdown:참조\n", "## tangdown:참조\n- `서버` 는 `yongol/serve` 에서 참조한다\n", 1) + serve
	through := strings.Replace(service, serve, "  2. `Start` 한다\n", 1) + "- `Start` 를 한다면\n  1. `서버`.`Run` 한다\n"
	// One app with both contracts: Health is HTTP only, Rebuild a command only, Login both.
	one := specsWith(map[string]string{
		"manifest.yaml":                  strings.Replace(offFrontendManifest, "backend:", "backend:\n  controller: [openapi, opencli]", 1),
		"shop/api/opencli.yaml":          contract,
		"shop/features.yaml":             strings.Replace(goodFeatures, "path: POST /login", "path: [POST /login, shop sign-in]", 1) + rebuild,
		"shop/services/index/Rebuild.md": service,
	})
	delete(one, "dbs/main/models/user/users.sql") // gen would ask for a sqlc.yaml
	// Two apps with one contract each.
	two := specsWith(map[string]string{
		"manifest.yaml":                  one["manifest.yaml"],
		"tool/api/opencli.yaml":          strings.Replace(contract, "  shop sign-in: {kind: action, x-tangdown: Login}\n", "", 1),
		"tool/features.yaml":             "features:\n" + rebuild,
		"tool/services/index/Rebuild.md": service,
	})
	with := func(base map[string]string, name, from, to string) string {
		specs := maps.Clone(base)
		specs[name] = strings.Replace(base[name], from, to, 1)
		if specs[name] == base[name] {
			t.Fatalf("%s has no %q", name, from)
		}
		if to == "" && from == base[name] {
			delete(specs, name)
		}
		return writeTree(t, specs)
	}
	mockTidy(t, false)
	good, pair := writeTree(t, one), writeTree(t, two)
	for _, c := range []struct {
		name string
		args []string
		code int
		out  []string
	}{
		{"one app", []string{"check", good}, exitOK, []string{"check 0, lint 0"}},
		{"two apps", []string{"check", pair}, exitOK, []string{"check 0, lint 0"}},
		{"features", []string{"features", "check", good}, exitOK, []string{"check 0, lint 0"}},
		{"app features", []string{"features", "check", filepath.Join(good, "shop")}, exitOK, []string{"check 0, lint 0"}},
		{"opencli", []string{"opencli", "check", pair}, exitOK, []string{"check 0, lint 0"}},
		{"openapi", []string{"openapi", "check", pair}, exitOK, []string{"check 0, lint 0"}},
		{"tangdown", []string{"tangdown", "check", pair}, exitOK, []string{"check 0, lint 0"}},
		{"command missing", []string{"check", with(one, "shop/api/opencli.yaml", "  shop sign-in: {kind: action, x-tangdown: Login}\n", "")}, exitCheck, []string{`features op "Login" has no command "shop sign-in"`, "check 1,"}},
		{"route only", []string{"check", with(one, "shop/features.yaml", "[POST /login, shop sign-in]", "POST /login")}, exitCheck, []string{"FTOCV-001", "check 1,"}},
		{"command only", []string{"check", with(one, "shop/features.yaml", "[POST /login, shop sign-in]", "shop sign-in")}, exitCheck, []string{"FTOAV-002", "has no HTTP path", "FTMFV-001"}},
		{"no route for the op", []string{"check", with(one, "shop/features.yaml", "path: shop rebuild", "path: [POST /rebuild, shop rebuild]")}, exitCheck, []string{`features op "Rebuild" has no OpenAPI operation`, "check 1,"}},
		{"same door twice", []string{"check", with(one, "shop/features.yaml", "[POST /login, shop sign-in]", "[POST /login, POST /sign-in, shop sign-in]")}, exitCheck, []string{"FTV-031", "check 1,"}},
		{"contract of the op missing", []string{"check", with(two, "tool/features.yaml", "path: shop rebuild", "path: [POST /rebuild, shop rebuild]")}, exitCheck, []string{"FTOAV-001", "check 1,"}},
		{"command in the web app", []string{"check", with(two, "shop/features.yaml", "path: POST /login", "path: [POST /login, shop sign-in]")}, exitCheck, []string{"FTOCV-001", "its app has no api/opencli.yaml", "check 1,"}},
		{"missing contract", []string{"check", with(two, "tool/api/opencli.yaml", two["tool/api/opencli.yaml"], "")}, exitCheck, []string{`MFV-077`, `app "tool" has none`, "declares opencli, but no app has"}},
		{"inherited", []string{"check", with(two, "manifest.yaml", "roles: []", "roles: []\nextends: ../base")}, exitCheck, []string{"MFP-001", "OpenCLI template"}},
		{"list with one contract", []string{"features", "check", with(one, "manifest.yaml", "[openapi, opencli]", "openapi")}, exitCheck, []string{"FTV-031", "declares one contract"}},
		{"serve through a flow", []string{"check", with(one, "shop/services/index/Rebuild.md", service, through)}, exitOK, []string{"check 0, lint 0"}},
		{"no serve command", []string{"check", with(one, "shop/services/index/Rebuild.md", service, health)}, exitCheck, []string{"api/opencli.yaml", "OCTGV-002", "no command starts the servers", "check 1,"}},
		{"no serve command of two apps", []string{"check", with(two, "tool/services/index/Rebuild.md", service, health)}, exitCheck, []string{"OCTGV-002", "check 1,"}},
		{"unknown function", []string{"check", with(one, "shop/services/index/Rebuild.md", "`서버`.`Run`", "`서버`.`Stop`")}, exitCheck, []string{"YGV-034", "OCTGV-002"}},
		{"serve without commands", []string{"check", with(one, "manifest.yaml", "[openapi, opencli]", "openapi")}, exitCheck, []string{"YGV-034", "it has no server that a command starts"}},
		{"serve without a server", []string{"check", with(one, "manifest.yaml", "[openapi, opencli]", "opencli")}, exitCheck, []string{"YGV-034", "it has no server that a command starts"}},
		{"openapi alone", []string{"check", writeTree(t, goodSpecs)}, exitOK, []string{"check 0, lint 0"}},
	} {
		var stdout, stderr bytes.Buffer
		code := run(t, c.args, &stdout, &stderr)
		out := stdout.String() + stderr.String()
		missing := slices.ContainsFunc(c.out, func(want string) bool { return !strings.Contains(out, want) })
		if code != c.code || missing {
			t.Errorf("%s: exit %d, want %d and %q in\n%s", c.name, code, c.code, c.out, out)
		}
	}
}
