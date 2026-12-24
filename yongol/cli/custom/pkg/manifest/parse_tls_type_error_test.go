//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what Parse 타입 오류 — tls 블록과 그 안의 형 오류는 값 없이 종류만 적고, 다른 자리의 문구는 값을 그대로 싣는다
package manifest

import (
	"strings"
	"testing"
)

func TestParseTLSTypeError(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"  ws:\n    tls: \"SECRET\"\n", "backend.ws.tls must be a mapping, got !!str"},
		{"  http:\n    tls: |\n      -----BEGIN PRIVATE KEY-----\n      SECRET\n", "backend.http.tls must be a mapping, got !!str"},
		{"  ws:\n    tls: {key_env: 7345}\n", "backend.ws.tls.key_env must be a string, got !!int"},
		{"  http:\n    tls: {7345: SECRET}\n", "keys in backend.http.tls must be strings, got !!int"},
		{"  http:\n    tls: {cert_env: [SECRET]}\n", "backend.http.tls.cert_env must be a string, got a list"},
		{"  http:\n    port: \"SECRET\"\n", `backend.http.port must be an integer, got !!str "SECRET"`},
		{"  ws: SECRET\n", `backend.ws must be a mapping, got !!str "SECRET"`},
	} {
		_, diags := Parse("manifest.yaml", []byte("backend:\n"+tc.src))
		if len(diags) != 1 || diags[0].Code != CodeType || strings.TrimSpace(diags[0].Message) != tc.want {
			t.Errorf("want %q, got %v", tc.want, diags)
		}
	}
}
