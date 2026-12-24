//ff:func feature=generate type=test control=sequence
//ff:what generateOIDC 시험 — 블록이 없으면 아무것도 쓰지 않고, 있으면 Funcs가 yongol/oidc의 계약과 같은 internal/oidc를 쓰며, 그 패키지가 로컬 가짜 제공자와의 시험(testdata/oidc)을 통과한다
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangcore/go/pkg/custom"
)

func TestGenerateOIDC(t *testing.T) {
	dir := t.TempDir()
	m := &manifest.Manifest{Backend: manifest.Backend{Auth: &manifest.Auth{Type: "jwt"}}}
	if err := generateOIDC(dir, m); err != nil || len(readTree(t, dir)) != 0 {
		t.Fatalf("no block: %v, %v", err, readTree(t, dir))
	}
	m.Backend.Auth.OIDC = &manifest.OIDC{Issuer: "https://idp.example", ClientIDEnv: "OIDC_CLIENT_ID", ClientSecretEnv: "OIDC_CLIENT_SECRET", RedirectURLEnv: "OIDC_REDIRECT_URL", AllowedEmailsEnv: "OIDC_ALLOWED_EMAILS"}
	if err := generateOIDC(dir, m); err != nil {
		t.Fatal(err)
	}
	// The registry TANGDOWN is checked against (yongol/oidc) is the generated one.
	pkgs, _ := custom.ParseDir(filepath.Join(dir, "internal", "oidc"))
	if len(pkgs) != 1 || len(pkgs[0].Funcs) != 2 {
		t.Fatalf("Funcs of internal/oidc: %+v", pkgs)
	}
	start, finish := pkgs[0].Funcs[0], pkgs[0].Funcs[1]
	if start.Name != "Start" || len(start.In) != 0 || !slices.Equal(start.Out, []string{"location"}) ||
		finish.Name != "Finish" || !slices.Equal(finish.In, []string{"code", "state"}) || !slices.Equal(finish.Out, []string{"identity"}) {
		t.Errorf("Funcs of internal/oidc: %+v", pkgs[0].Funcs)
	}
	if testing.Short() {
		return
	}
	src, err := os.ReadFile("testdata/oidc/oidc_test.go.txt")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "internal", "oidc", "oidc_test.go"), src, 0600); err != nil {
		t.Fatal(err)
	}
	if err := renderTemplate("go.mod.tmpl", filepath.Join(dir, "go.mod"), goModData{Module: "example.com/be", HTTP: true, OIDC: true, Replaces: replacesFor(false)}); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "test", "-mod=mod", "./internal/oidc")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}
