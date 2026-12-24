//ff:type feature=asyncapi type=model
//ff:what Document — 진단 없이 읽힌 AsyncAPI 문서 하나(역할, 서버, 채널, 오퍼레이션을 원문 순서로)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Document is one AsyncAPI document that yielded no diagnostics. Servers,
// Channels and Operations keep the order of the file. The document of a
// broker other than ws and wss (RoleClient) is checked only as far as its references: its messages carry
// no Payload and no CorrelationID, and no channel has Frames.
type Document struct {
	Path       string
	Version    string // the asyncapi field, always 3.1.0
	Info       Info
	Role       Role
	Servers    []Server // exactly one when HasMessages
	Channels   []*Channel
	Operations []*Operation
	Pos        diagnostic.Pos // start of the document
}
