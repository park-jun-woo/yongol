//ff:func feature=generate type=test control=iteration dimension=1
//ff:what DB와 세션 검사가 있는 ws 프로젝트 — cmd/main.go가 세션 설정으로 풀을 열고 모듈이 vet을 통과하며, 만든 Bearer는 토큰 없음·sid 없음은 거절, 저장소 장애는 오류로 알리고 Allowed는 역할을 본다
package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestGenerateBearer(t *testing.T) {
	for _, tool := range []string{"oapi-codegen", "sqlc"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not on PATH")
		}
	}
	fs, arts := socketSpecs(t, "  controller: [openapi, asyncapi]\n  auth: {type: jwt, user_table: users, claims: {ID: \"id:int64\", Role: \"role:string\"}}\n  rate_limit: {Login: {rate: 100, period: 1m}}\n  ws: {port: 8443, tls: {cert_env: CERT, key_env: KEY, client_ca_env: CA}}\n", "web", "relay")
	db := sqlcSpecs(t, map[string]string{"specs/dbs/main/models/user/session.sql": "-- name: UserSessionAuthorize :one\nSELECT true AS valid FROM users WHERE id = @user_id AND email = @sid::text AND email = @role::text;\n"})
	if err := os.CopyFS(filepath.Join(fs.SpecsDir, "dbs"), os.DirFS(filepath.Join(db, "specs", "dbs"))); err != nil {
		t.Fatal(err)
	}
	fs = yongol.ParseAll(fs.SpecsDir)
	fs.Manifest.Manifest.Backend.Auth.SessionChecks = []string{"*"}
	if err := Generate(fs, arts); err != nil {
		t.Fatal(err)
	}
	backend := filepath.Join(arts, "backend")
	if src := readTree(t, backend)["cmd/main.go"]; !strings.Contains(src, `RuntimeParams["yongol.session_ttl"]`) || !strings.Contains(src, "defer pool.Close()") {
		t.Errorf("cmd/main.go:\n%s", src)
	}
	if testing.Short() {
		return
	}
	src, err := os.ReadFile("testdata/bearer_test.go.txt")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backend, "internal", "middleware", "bearer_test.go"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	goIn(t, backend, nil, "vet", "-mod=mod", "./...")
	goIn(t, backend, nil, "test", "-mod=mod", "./internal/middleware")
}
