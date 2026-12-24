//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mx04TLSBlock — tls 블록에 cert_env나 key_env가 없거나, client_ca_env를 빈 값으로 적었거나, 그 리스너를 여는 계약이 선언되지 않았다
package manifest

// mx04TLSBlock finds a tls block that would not open the listener it asks
// for: no declared contract has the server, the certificate or the key is
// not named, or client_ca_env is written without a name (which would turn
// mutual TLS off). The server never falls back to less than declared.
func mx04TLSBlock(in *input) []Finding {
	var out []Finding
	for _, l := range listeners(in) {
		ca := l.Path + ".client_ca_env"
		switch {
		case !l.Opened:
			out = append(out, Finding{Path: l.Path, Message: l.Path + " is declared, but backend.controller does not declare " + l.Kind + ", so there is no such server"})
		case l.TLS == nil || l.TLS.CertEnv == "" || l.TLS.KeyEnv == "":
			out = append(out, Finding{Path: l.Path, Message: l.Path + " needs both cert_env and key_env"})
		case l.TLS.ClientCAEnv == "" && in.written(ca):
			out = append(out, Finding{Path: ca, Message: ca + " is written but names no environment variable"})
		}
	}
	return out
}
