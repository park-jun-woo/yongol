//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 만든 서버를 실제로 띄운다(testdata/serve_e2e.go.txt) — HTTPS·평문 거절·클라이언트 인증서 없음·틀림·맞음, ws 인증 대안과 역할, 인증서 파일·포트 문제로 시작 실패, SIGTERM에 1001과 종료 코드 0
package generate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGeneratedServers(t *testing.T) {
	if testing.Short() {
		t.Skip("runs generated servers")
	}
	if _, err := exec.LookPath("oapi-codegen"); err != nil {
		t.Skip("oapi-codegen not on PATH")
	}
	src, err := os.ReadFile("testdata/serve_e2e.go.txt")
	if err != nil {
		t.Fatal(err)
	}
	const auth = "  auth: {type: jwt, user_table: users, claims: {ID: \"id:int64\", Role: \"role:string\"}}\n  rate_limit: {Login: {rate: 100, period: 1m}}\n"
	const mutual = "{cert_env: CERT, key_env: KEY, client_ca_env: CA}"
	for mode, tc := range map[string]struct {
		backend, run string
		apps         []string
	}{
		"sockets": {"  controller: [openapi, asyncapi]\n" + auth + "  http: {tls: " + mutual + "}\n  ws: {port: 8443, tls: " + mutual + "}\n", "cmd", []string{"web", "relay", "agents", "staff"}},
		"command": {"  controller: [opencli, asyncapi]\n  ws: {port: 8443, tls: " + mutual + "}\n", "cmd/tool serve", []string{"tool", "agents"}},
		"https":   {auth + "  http: {tls: {cert_env: CERT, key_env: KEY}}\n", "cmd", []string{"web"}},
	} {
		t.Run(mode, func(t *testing.T) {
			fs, arts := socketSpecs(t, tc.backend, tc.apps...)
			dir := filepath.Join(arts, "backend")
			if err := errors.Join(Generate(fs, arts), os.WriteFile(filepath.Join(dir, "e2e_test.go"), src, 0o644)); err != nil {
				t.Fatal(err)
			}
			goIn(t, dir, []string{"E2E=" + mode + " " + tc.run}, "test", "-mod=mod", "-count=1", ".")
		})
	}
}
