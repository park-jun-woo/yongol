//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what 리스너 진단: tls 블록의 빠진 값·null·빈 client_ca_env·이름 꼴·없는 서버, ws 포트의 누락·범위·겹침
package manifest

import (
	"slices"
	"strings"
	"testing"
)

func TestCheckListeners(t *testing.T) {
	const tls = "{cert_env: CERT, key_env: KEY, client_ca_env: CA}"
	doc := func(controller, listeners string) string {
		return baseManifest("", "  rate_limit:\n    Login: {rate: 5, period: 1m}\n  controller: "+controller+"\n"+listeners, "")
	}
	http := func(tls string) string { return "  http: {trusted_proxies: ['10.0.0.0/8'], tls: " + tls + "}\n" }
	plain := "  http: {trusted_proxies: ['10.0.0.0/8']}\n"
	for _, tc := range []struct{ name, src, want string }{
		{"both", doc("[openapi, asyncapi]", http(tls)+"  ws: {port: 8443, tls: "+tls+"}\n"), ""},
		{"server certificate only", doc("openapi", http("{cert_env: CERT, key_env: KEY}")), ""},
		{"no key", doc("openapi", http("{cert_env: CERT}")), "MFV-078 needs both cert_env and key_env"},
		{"empty block", doc("openapi", http("{}")), "MFV-078 needs both"},
		{"null block", doc("openapi", http("null")), "MFV-078 needs both"},
		{"null ws block", doc("asyncapi", plain+"  ws: {port: 8443, tls: }\n"), "MFV-078 needs both"},
		{"empty client CA", doc("openapi", http("{cert_env: CERT, key_env: KEY, client_ca_env: ''}")), "MFV-078 names no environment variable"},
		{"null client CA", doc("openapi", http("{cert_env: CERT, key_env: KEY, client_ca_env: }")), "MFV-078 names no environment variable"},
		{"path", doc("openapi", http("{cert_env: /etc/cert.pem, key_env: KEY}")), "MFV-079 backend.http.tls.cert_env is not"},
		{"unknown key", doc("openapi", http("{cert_env: CERT, key_env: KEY, min: '1.2'}")), "MFP-003"},
		{"no HTTP server", doc("opencli", http(tls)), "MFV-078 does not declare openapi"},
		{"no ws server", doc("openapi", plain+"  ws: {port: 8443}\n"), "MFV-080 does not declare asyncapi"},
		{"no port", doc("asyncapi", plain+"  ws: {}\n"), "MFV-080 it has no default"},
		{"port range", doc("asyncapi", plain+"  ws: {port: 65536}\n"), "MFV-080 between 1 and 65535"},
		{"HTTP port", doc("[openapi, asyncapi]", plain+"  ws: {port: 8080}\n"), "MFV-080 also the port of the HTTP server"},
		{"8080 without HTTP", doc("asyncapi", plain+"  ws: {port: 8080}\n"), ""},
	} {
		var got []string
		for _, d := range specsDiagsBare(t, tc.src) {
			got = append(got, d.Code+" "+d.Message)
		}
		code, text, _ := strings.Cut(tc.want, " ")
		hit := func(s string) bool { return strings.HasPrefix(s, code) && strings.Contains(s, text) }
		if tc.want == "" && len(got) > 0 || tc.want != "" && (len(got) != 1 || !slices.ContainsFunc(got, hit)) {
			t.Errorf("%s: want one %q, got %v", tc.name, tc.want, got)
		}
	}
}
