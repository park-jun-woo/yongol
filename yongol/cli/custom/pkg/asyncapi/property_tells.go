//ff:func feature=asyncapi type=util control=sequence
//ff:what Property.tells — 메시지를 가르는 데 쓸 수 있는 속성인가(required이고 const가 문자열·수·불리언)
package asyncapi

import "bytes"

func (p *Property) tells() bool {
	return p.Required && p.Const != nil && !bytes.ContainsAny(p.Const[:1], "{[n")
}
