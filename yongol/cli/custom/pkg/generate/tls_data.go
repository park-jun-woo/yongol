//ff:type feature=generate type=model
//ff:what tlsData — 생성 서버 리스너 하나의 TLS 값(PEM 경로를 담은 환경 변수 이름, 클라이언트 인증서 요구 방식)
package generate

// tlsData is the TLS of one listener of the generated servers: the names of
// the environment variables that hold the PEM file paths (manifest tls) and
// the crypto/tls constant that says what is asked of client certificates.
type tlsData struct {
	CertEnv     string
	KeyEnv      string
	ClientCAEnv string // "" = no client certificates
	ClientAuth  string // tls.ClientAuthType constant name
}
