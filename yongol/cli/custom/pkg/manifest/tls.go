//ff:type feature=manifest type=model
//ff:what TLS — backend.http.tls·backend.ws.tls(PEM 파일 경로를 담은 환경 변수의 이름)
package manifest

// TLS is the tls block of a listener (backend.http.tls, backend.ws.tls).
// Every value is the name of an environment variable that holds the path
// of a PEM file: neither a path nor a key is written in manifest.yaml.
// ClientCAEnv turns mutual TLS on.
type TLS struct {
	CertEnv     string `yaml:"cert_env"`
	KeyEnv      string `yaml:"key_env"`
	ClientCAEnv string `yaml:"client_ca_env"`
}
