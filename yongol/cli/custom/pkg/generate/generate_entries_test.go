//ff:func feature=generate type=test control=iteration dimension=1
//ff:what 진입점 시험 — 계약 조합마다 나오는 파일과 없는 파일, 기대한 글, 만든 모듈의 vet: ws만·공개, HTTP와 ws, 명령과 ws, 클라이언트 전용 asyncapi와 명령, TLS만 더한 HTTP
package generate

import (
	"os/exec"
	"testing"
)

func TestGenerateEntries(t *testing.T) {
	if _, err := exec.LookPath("oapi-codegen"); err != nil {
		t.Skip("oapi-codegen not on PATH")
	}
	const auth = "  auth: {type: jwt, user_table: users, claims: {ID: \"id:int64\", Role: \"role:string\"}}\n  rate_limit: {Login: {rate: 100, period: 1m}}\n"
	const wsTLS = "  ws: {port: 8443, tls: {cert_env: CERT, key_env: KEY, client_ca_env: CA}}\n"
	for name, tc := range map[string]struct {
		backend string
		apps    []string
		want    map[string]string // file → text it has ("" = any)
		none    []string
	}{
		"open socket": {
			"  controller: asyncapi\n  ws: {port: 8081}\n  http: {body_limit: 1MiB}\n", []string{"open"},
			map[string]string{
				"cmd/main.go": "serve.Run(", "internal/serve/ws.go": "const frameLimit = 1048576", "internal/serve/serve.go": "Receive_open_Open(ctx context.Context, call async.Call) (map[string]any, error)",
				"go.mod": "github.com/coder/websocket v1.8.17", "internal/convert/convert.go": "",
			},
			[]string{"internal/serve/http.go", "internal/serve/validate_request.go", "internal/serve/tls.go", "internal/middleware/bearer.go", "internal/api/open/server.gen.go", "cmd/validate_request.go"},
		},
		"http and sockets": {
			"  controller: [openapi, asyncapi]\n" + auth + wsTLS, []string{"web", "relay", "agents", "staff"},
			map[string]string{
				"cmd/main.go": "serve.Init(&service.Server{})", "internal/serve/serve.go": "{httpServer(server), wsServer(server)}", "internal/serve/http.go": "func envInt(",
				"internal/serve/ws.go": `tlsConfig("CERT", "KEY", "CA", tls.VerifyClientCertIfGiven)`, "internal/serve/tls.go": "MinVersion: tls.VersionTLS13",
				"internal/middleware/bearer.go": "func Allowed(", "internal/middleware/auth.go": `c.Set("current-claim", claims)`, "internal/middleware/host.go": "",
			},
			[]string{"cmd/validate_request.go"},
		},
		"command and sockets": {
			"  controller: [opencli, asyncapi]\n" + wsTLS, []string{"tool", "agents"},
			map[string]string{
				"cmd/tool/main.go": "serve.Init(&handlers.Server{})", "internal/serve/ws.go": "tls.RequireAndVerifyClientCert)", "go.mod": "github.com/spf13/cobra ",
			},
			[]string{"cmd/main.go", "internal/serve/http.go", "internal/middleware/bearer.go"},
		},
		"all three": {
			"  controller: [openapi, opencli, asyncapi]\n" + auth + wsTLS, []string{"web", "tool", "relay"},
			map[string]string{"cmd/tool/main.go": "serve.Init(", "internal/serve/http.go": "", "internal/serve/ws.go": "", "internal/middleware/bearer.go": ""},
			[]string{"cmd/main.go"},
		},
		"client of a broker": {
			"  controller: [opencli, asyncapi]\n", []string{"plain", "broker"},
			map[string]string{"cmd/plain/main.go": "signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)", "go.mod": "github.com/spf13/cobra "},
			[]string{"cmd/main.go", "internal/serve/serve.go", "internal/async/async.go", "internal/service/server.go"},
		},
		"https": {
			auth + "  http: {tls: {cert_env: CERT, key_env: KEY, client_ca_env: CA}}\n", []string{"web"},
			map[string]string{"cmd/main.go": `srv.ListenAndServeTLS("", "")`, "cmd/validate_request.go": ""},
			[]string{"internal/serve/serve.go", "internal/middleware/bearer.go"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			checkEntries(t, tc.backend, tc.apps, tc.want, tc.none)
		})
	}
}
