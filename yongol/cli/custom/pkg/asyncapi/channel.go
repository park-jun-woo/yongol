//ff:type feature=asyncapi type=model
//ff:what Channel — channels의 항목 하나(접속 경로, 메시지, 거절 메시지, receive 메시지를 가르는 서명)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Channel is one entry of channels.
type Channel struct {
	Key          string
	Address      string // "" when a client document leaves it out or null
	Messages     []*Message
	ErrorMessage *Message       // the message x-yongol-error names; nil without it
	Frames       []Frame        // one per receive operation, in file order
	Pos          diagnostic.Pos // the channel key
	AddressPos   diagnostic.Pos // the address value; Pos when it is not written
	ErrorPos     diagnostic.Pos // the x-yongol-error value; zero without it
}
