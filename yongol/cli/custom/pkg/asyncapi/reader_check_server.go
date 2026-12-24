//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkServer — ws·wss 문서의 서버는 정확히 하나(AAV-003), 부분집합 키와 host 꼴, 인증 대안
package asyncapi

import (
	"fmt"
	"strings"
)

func (r *reader) checkServer() {
	for i, e := range entries(find(r.root, "servers").val) {
		if i > 0 {
			r.report(CodeServer, e.key, fmt.Sprintf("server %q: a ws or wss document has exactly one server", e.key.Value), "The ports the app listens on belong to manifest backend.ws, the address a client dials to its own settings")
			continue
		}
		if !r.inPlace(e.val, "a server") {
			continue
		}
		r.checkFields(e.val, "server")
		if host := find(e.val, "host").val; host.Value == "" || strings.ContainsAny(host.Value, "/?#{} \t") {
			r.report(CodeServer, host, fmt.Sprintf("host %q is not a host with an optional port", host.Value), "Write only the host and port, such as 127.0.0.1:8443; the path is the channel address")
		}
		for _, s := range items(find(e.val, "security").val) {
			r.readSecurity(s)
		}
		r.checkClientSecurity()
	}
}
