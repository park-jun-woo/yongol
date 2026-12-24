//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkClientSecurity — 클라이언트가 평문 ws로는 낼 수 없는 인증(X509)을 적었는지(AAV-003). 서버 쪽은 manifest의 tls와 대조한다(AAMFV-001)
package asyncapi

func (r *reader) checkClientSecurity() {
	if !r.dials || r.doc.Servers[0].Protocol != "ws" {
		return
	}
	protocol := find(entries(find(r.root, "servers").val)[0].val, "protocol").val
	for _, s := range r.doc.Servers[0].Security {
		if s.Type == "X509" {
			r.report(CodeServer, protocol, "security has X509, but protocol is ws: a client certificate goes with TLS only", "Write protocol: wss, or drop X509")
		}
	}
}
