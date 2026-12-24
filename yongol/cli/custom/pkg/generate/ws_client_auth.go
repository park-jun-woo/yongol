//ff:func feature=generate type=util control=iteration dimension=1
//ff:what wsClientAuth — WebSocket 리스너가 클라이언트 인증서를 요구하는 방식: 모든 app이 인증서만 받거나 아무도 받지 않으면 필수, 섞이면 낼 때만 확인
package generate

// wsClientAuth returns the crypto/tls constant of the listener the apps
// share, for a manifest with client_ca_env. A certificate is required when
// X509 is the only way into every app, and when no app names it (then
// client_ca_env alone asks for mutual TLS). Otherwise some client may come
// without one: a certificate is verified when given and each app decides.
func wsClientAuth(apps []backendApp) string {
	named, other := false, false
	for _, a := range apps {
		w := wsAppFor(a)
		named = named || w.Cert
		other = other || w.Bearer || w.Keys != "" || !w.Cert
	}
	if named && other {
		return "VerifyClientCertIfGiven"
	}
	return "RequireAndVerifyClientCert"
}
