//ff:func feature=asyncapi type=util control=sequence
//ff:what differentType — 두 메시지가 모두 correlationId를 갖는데 속성의 형이 다른가
package asyncapi

import "slices"

func differentType(a, b *Message) bool {
	p, q := correlated(a), correlated(b)
	return p != nil && q != nil && !slices.Equal(p.Types, q.Types)
}
