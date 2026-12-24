//ff:func feature=generate type=util control=sequence
//ff:what tlsFor — manifest tls 블록의 생성 값(블록이 없으면 nil). client_ca_env가 없으면 클라이언트 인증서를 묻지 않는다
package generate

import "github.com/park-jun-woo/yongol/pkg/manifest"

// tlsFor returns the TLS values of the manifest block t, nil without one.
// clientAuth is what a listener with client_ca_env asks of its clients.
func tlsFor(t *manifest.TLS, clientAuth string) *tlsData {
	if t == nil {
		return nil
	}
	if t.ClientCAEnv == "" {
		clientAuth = "NoClientCert"
	}
	return &tlsData{CertEnv: t.CertEnv, KeyEnv: t.KeyEnv, ClientCAEnv: t.ClientCAEnv, ClientAuth: clientAuth}
}
