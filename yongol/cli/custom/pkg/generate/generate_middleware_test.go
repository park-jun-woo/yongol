//ff:func feature=generate type=test control=iteration dimension=1
//ff:what generateMiddleware 시험 — 없으면 아무것도, strict 형·인증(app 역할 403, 공개 op 통과)·요청 제한 파일, 호스트 제한(404) 파일, 쓰기 실패는 오류
package generate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateMiddleware(t *testing.T) {
	dir := t.TempDir()
	if err := generateMiddleware(dir, "m", nil, nil, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "internal", "middleware")); !os.IsNotExist(err) {
		t.Errorf("nothing declared: middleware written (%v)", err)
	}
	auth := &authData{Module: "m", SecretEnv: "S", Mode: "bearer", Claims: []claimData{{"id", "id"}, {"roles", "roles"}}, PublicOps: []string{"Login"}, RoleClaims: []string{"roles"}}
	if err := generateMiddleware(dir, "m", auth, []rateData{{"Login", 5, "time.Duration(60000000000)"}}, false); err != nil {
		t.Fatal(err)
	}
	mw := filepath.Join(dir, "internal", "middleware")
	for _, f := range []string{"strict.go", "auth.go", "rate_limit.go"} {
		if _, err := os.Stat(filepath.Join(mw, f)); err != nil {
			t.Error(err)
		}
	}
	if _, err := os.Stat(filepath.Join(mw, "host.go")); !os.IsNotExist(err) {
		t.Errorf("no domains: host.go written (%v)", err)
	}
	src, _ := os.ReadFile(filepath.Join(mw, "auth.go"))
	for _, s := range []string{
		"func AppRoles(allowed []string) StrictMiddlewareFunc",
		"if publicOps[operationID] {\n\t\t\treturn handler\n\t\t}",
		"c.AbortWithStatusJSON(http.StatusForbidden",
		"var roleClaims = []string{\n\t\"roles\",\n}",
	} {
		if !strings.Contains(string(src), s) {
			t.Errorf("auth.go: want %q\n%s", s, src)
		}
	}
	if strings.Contains(string(src), "internal/api") {
		t.Errorf("auth.go imports an app api package:\n%s", src)
	}

	hostOnly := t.TempDir()
	if err := generateMiddleware(hostOnly, "m", nil, nil, true); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(hostOnly, "internal", "middleware", "host.go"))
	if err != nil || !strings.Contains(string(src), "func Hosts(hosts []string) gin.HandlerFunc") || !strings.Contains(string(src), "http.StatusNotFound") || !strings.Contains(string(src), "strings.EqualFold") {
		t.Errorf("host.go (%v):\n%s", err, src)
	}
	if _, err := os.Stat(filepath.Join(hostOnly, "internal", "middleware", "strict.go")); !os.IsNotExist(err) {
		t.Errorf("hosts only: strict.go written (%v)", err)
	}

	blocked := writeTree(t, map[string]string{"internal/middleware": "x"})
	if err := generateMiddleware(blocked, "m", auth, nil, false); err == nil {
		t.Error("strict: want a write error")
	}
	if err := generateMiddleware(blocked, "m", nil, nil, true); err == nil {
		t.Error("host: want a write error")
	}
	if err := generateMiddleware(writeTree(t, map[string]string{"internal/middleware/auth.go/x": "x"}), "m", auth, nil, false); err == nil {
		t.Error("auth: want a write error")
	}
	if err := generateMiddleware(writeTree(t, map[string]string{"internal/middleware/rate_limit.go/x": "x"}), "m", nil, []rateData{{"X", 1, "1"}}, false); err == nil {
		t.Error("rate limit: want a write error")
	}
}
