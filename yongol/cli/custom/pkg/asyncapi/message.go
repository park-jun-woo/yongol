//ff:type feature=asyncapi type=model
//ff:what Message — 채널의 메시지 하나(키, payload, correlationId)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Message is one entry of a channel's messages. Channels that $ref the same
// component each have their own Message and share Payload and CorrelationID.
type Message struct {
	Key           string
	Payload       *Payload       // nil in a client document
	CorrelationID *CorrelationID // nil without correlationId
	Pos           diagnostic.Pos // the key in the channel's messages
}
