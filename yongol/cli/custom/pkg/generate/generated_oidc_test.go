//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 외부 로그인이 있는 서버를 세 진입점으로 실제로 띄운다(testdata/oidc_e2e.go.txt) — cmd/main.go, 명령이 띄우는 internal/serve, cmd/main.go가 띄우는 internal/serve(WebSocket). 설정이 비면 시작 실패, 가짜 제공자와 왕복, 접근 기록에 code 없음
package generate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGeneratedOIDC(t *testing.T) {
	if testing.Short() {
		t.Skip("runs generated servers")
	}
	if _, err := exec.LookPath("oapi-codegen"); err != nil {
		t.Skip("oapi-codegen not on PATH")
	}
	src, err := os.ReadFile("testdata/oidc_e2e.go.txt")
	if err != nil {
		t.Fatal(err)
	}
	for mode, tc := range map[string]struct {
		cookie    bool
		rest, run string
		more      map[string]string
	}{
		"main": {run: "cmd"},
		"command": {cookie: true, rest: "  controller: [openapi, opencli]\n", run: "cmd/tool serve", more: map[string]string{
			"tool/features.yaml":          "features: []\n",
			"tool/api/opencli.yaml":       "opencliVersion: 1.0.0-alpha.16\ninfo: {title: Tool, binary: tool, version: 1.0.0}\ncommands:\n  tool serve: {kind: action}\n",
			"tool/services/core/Serve.md": "# 서버\n\n## tangdown:주제\n- 이 문서는 `core` 의 `Serve` 이다\n\n## tangdown:참조\n- `서버` 는 `yongol/serve` 에서 참조한다\n\n## tangdown:업무\n- `Serve` 를 한다면\n  1. `서버`.`Run` 한다\n",
		}},
		"sockets": {cookie: true, rest: "  controller: [openapi, asyncapi]\n  ws: {port: 8443}\nweb: {route_prefix: /}\nopen: {route_prefix: /open}\n", run: "cmd", more: map[string]string{
			"open/features.yaml":         "features: []\n",
			"open/api/asyncapi.yaml":     asyncDoc("ws", "[]", "Open"),
			"open/services/core/Open.md": "# 업무\n\n## tangdown:주제\n- 이 문서는 `core` 의 `Open` 이다\n\n## tangdown:참조\n- `response` 는 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `Open` 를 한다면\n  1. {id: 1} 로 `response`.`JSON` 한다\n",
		}},
	} {
		t.Run(mode, func(t *testing.T) {
			provider := freeAddr(t) // it starts after the server
			fs, arts := oidcSpecs(t, "http://"+provider, tc.cookie, tc.rest, tc.more)
			dir := filepath.Join(arts, "backend")
			if err := errors.Join(Generate(fs, arts), os.WriteFile(filepath.Join(dir, "e2e_test.go"), src, 0o600)); err != nil {
				t.Fatal(err)
			}
			goIn(t, dir, []string{"E2E=" + provider + " " + tc.run}, "test", "-mod=mod", "-count=1", ".")
		})
	}
}
