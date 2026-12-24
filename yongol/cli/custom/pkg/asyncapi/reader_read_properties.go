//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.readProperties — 최상위 속성을 원문 순서로 읽고, kebab 키가 맥락 키 꼴이며 겹치지 않는지(AAV-010) 본다
package asyncapi

import (
	"fmt"
	"regexp"
	"slices"
)

// contextKey is the form TANGDOWN accepts for a context key.
var contextKey = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

func (r *reader) readProperties(m *Message) {
	required := toStrings(find(m.Payload.root, "required").val)
	taken := map[string]string{}
	for _, e := range entries(find(m.Payload.root, "properties").val) {
		n := r.target(e.val)
		p := Property{Name: e.key.Value, Key: kebab(e.key.Value), Pos: r.pos(e.key), Types: toStrings(find(n, "type").val), Format: text(find(n, "format").val), node: n}
		p.Required = slices.Contains(required, p.Name)
		if c := find(n, "const").val; c != nil {
			p.Const = encode(plain(toJSON(c)))
		}
		m.Payload.Properties = append(m.Payload.Properties, p)
		first, repeated := taken[p.Key]
		if repeated {
			r.report(CodePayload, e.key, fmt.Sprintf("properties %q and %q of message %q have the same context key %q", first, p.Name, m.Key, p.Key), "")
		}
		if !contextKey.MatchString(p.Key) {
			r.report(CodePayload, e.key, fmt.Sprintf("property %q of message %q makes no context key (%q is not lower kebab-case)", p.Name, m.Key, p.Key), "Use ASCII letters, digits and _ and start with a letter: occurred_at, occurredAt")
		}
		taken[p.Key] = p.Name
	}
}
