//ff:func feature=manifest type=test control=iteration dimension=1
//ff:what 외부 로그인 진단: 빠진 키, issuer의 꼴(https, 루프백 http, 사용자 정보·query·fragment), 이름이 아닌 값(값을 되풀이하지 않음), openapi 없는 프로젝트
package manifest

import (
	"strings"
	"testing"
)

func TestCheckOIDC(t *testing.T) {
	envs := ", client_id_env: ID, client_secret_env: SECRET, redirect_url_env: URL, allowed_emails_env: EMAILS}"
	doc := func(controller, oidc string) string {
		return baseManifest("  auth:\n    type: jwt\n    user_table: users\n    claims: {ID: 'id:int64'}\n    oidc: "+oidc+"\n",
			"  rate_limit:\n    Login: {rate: 5, period: 1m}\n  http: {trusted_proxies: ['10.0.0.0/8']}\n  controller: "+controller+"\n", "")
	}
	issuer := func(s string) string { return doc("openapi", "{issuer: '"+s+"'"+envs) }
	for _, tc := range []struct{ name, src, want string }{
		{"good", issuer("https://accounts.google.com"), ""},
		{"path", issuer("https://login.example.com/tenant/v2.0/"), ""},
		{"beside commands", doc("[openapi, opencli]", "{issuer: 'https://a.example'"+envs), ""},
		{"loopback", issuer("http://127.0.0.1:9000"), ""},
		{"loopback v6", issuer("http://[::1]:9000"), ""},
		{"localhost", issuer("http://localhost:9000"), ""},
		{"empty value", doc("openapi", ""), ""},
		{"http", issuer("http://login.example.com"), "MFV-084 is not an absolute https URL"},
		{"http looks local", issuer("http://localhost.example.com"), "MFV-084 is not an absolute https URL"},
		{"no scheme", issuer("accounts.google.com"), "MFV-084 is not an absolute https URL"},
		{"no host", issuer("https:///a"), "MFV-084 is not an absolute https URL"},
		{"other scheme", issuer("ftp://127.0.0.1"), "MFV-084 is not an absolute https URL"},
		{"user", issuer("https://hidden:pw@a.example"), "MFV-084 must not hold a user"},
		{"query", issuer("https://a.example?hidden"), "MFV-084 must not hold a user"},
		{"empty fragment", issuer("https://a.example#"), "MFV-084 must not hold a user"},
		{"no issuer", doc("openapi", "{client_id_env: ID"+strings.TrimPrefix(envs, ", client_id_env: ID")), "MFV-084 issuer is missing"},
		{"no emails", doc("openapi", "{issuer: 'https://a.example'"+strings.Replace(envs, ", allowed_emails_env: EMAILS", "", 1)), "MFV-084 allowed_emails_env is missing"},
		{"empty secret", doc("openapi", "{issuer: 'https://a.example'"+strings.Replace(envs, "SECRET", "''", 1)), "MFV-084 client_secret_env is missing"},
		{"email", doc("openapi", "{issuer: 'https://a.example'"+strings.Replace(envs, "EMAILS", "hidden@example.com", 1)), "MFV-085 allowed_emails_env is not an environment variable name"},
		{"unknown key", doc("openapi", "{scopes: [a], issuer: 'https://a.example'"+envs), "MFP-003 scopes"},
		{"commands alone", doc("opencli", "{issuer: 'https://a.example'"+envs), "MFV-086 does not declare openapi"},
	} {
		var got []string
		for _, d := range specsDiagsBare(t, tc.src) {
			got = append(got, d.Code+" "+d.Message)
		}
		code, text, _ := strings.Cut(tc.want, " ")
		all := strings.Join(got, "\n")
		if tc.want == "" && len(got) > 0 || tc.want != "" && (len(got) != 1 || !strings.HasPrefix(all, code) || !strings.Contains(all, text)) || strings.Contains(all, "hidden") {
			t.Errorf("%s: want one %q, got %v", tc.name, tc.want, got)
		}
	}
	bare := "{}"
	if got := specsDiagsBare(t, doc("openapi", bare)); len(got) != 5 {
		t.Errorf("empty block: want a finding per key, got %v", got)
	}
}
