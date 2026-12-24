//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what differences — 두 payload가 모두 required const로 가지면서 값이 다른 속성 이름들
package asyncapi

import "bytes"

func differences(a, b *Payload) []string {
	var out []string
	for i := range a.Properties {
		p := &a.Properties[i]
		q := b.Property(p.Name)
		if p.tells() && q != nil && q.tells() && !bytes.Equal(p.Const, q.Const) {
			out = append(out, p.Name)
		}
	}
	return out
}
