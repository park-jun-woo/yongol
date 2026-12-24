//ff:func feature=hurl type=accessor control=iteration dimension=1
//ff:what Template.String — 리터럴은 그대로, 자리표시자는 {{이름}}으로 이어 쓴다
package hurl

import "strings"

// String renders the template: literal parts as their decoded text and
// placeholders as "{{name}}", the form hurlfmt prints.
func (t Template) String() string {
	var b strings.Builder
	for _, p := range t.Parts {
		if p.Placeholder != nil {
			b.WriteString("{{" + p.Placeholder.Name + "}}")
			continue
		}
		b.WriteString(p.Text)
	}
	return b.String()
}
