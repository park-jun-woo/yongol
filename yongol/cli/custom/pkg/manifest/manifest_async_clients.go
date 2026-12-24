//ff:func feature=manifest type=accessor control=sequence
//ff:what Manifest.AsyncClients — app의 ws·wss AsyncAPI 문서가 바깥 서버에 접속하는 클라이언트 계약인지(asyncapi를 선언하지 않았고 backend.ws도 없다)
package manifest

// AsyncClients reports whether an api/asyncapi.yaml with a ws or wss server
// is the contract of an app that connects to someone else's server:
// backend.controller says which contracts the apps open, and asyncapi is
// not among them. A backend.ws without it is a server somebody meant to
// open (MFV-080), and a manifest that did not parse (no backend.module)
// says nothing: neither makes a client.
func (m *Manifest) AsyncClients() bool {
	return m != nil && m.Backend.Module != "" && m.Backend.WS == nil && !Resolve(m).Has(ControllerAsyncAPI)
}
