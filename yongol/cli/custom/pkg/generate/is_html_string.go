//ff:func feature=generate type=parser control=sequence
//ff:what isHTMLString — 매핑이 x-go-type을 더할 text/html 문자열 스키마인가(Go 형을 달리 정하는 필드가 있으면 오류)
package generate

import (
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"
)

// isHTMLString reports whether mapping n is a schema of type string and
// contentMediaType text/html that does not say x-go-type: string yet. Text
// under a contentEncoding is not HTML as it stands and is not one. A field
// that asks for another Go type is an error: the text could not be bound.
func isHTMLString(n *yaml.Node) (bool, error) {
	var keys map[string]yaml.Node
	if err := n.Decode(&keys); err != nil {
		return false, err
	}
	text := func(key string) string {
		v := keys[key]
		if v.Kind == yaml.AliasNode {
			v = *v.Alias
		}
		if key == "type" && v.Kind == yaml.SequenceNode && len(v.Content) == 1 {
			v = *v.Content[0]
		}
		return v.Value
	}
	if text("type") != "string" || text("contentMediaType") != "text/html" || text("contentEncoding") != "" {
		return false, nil
	}
	_, imported := keys["x-go-type-import"]
	_, named := keys["x-go-type-name"]
	if imported || named {
		return false, fmt.Errorf("line %d: x-go-type-import and x-go-type-name contradict contentMediaType text/html, which is bound as a Go string", n.Line)
	}
	// The formats oapi-codegen gives a type of their own.
	formats := []string{"byte", "binary", "date", "date-time", "duration", "email", "json", "uuid"}
	if f := text("format"); slices.Contains(formats, f) {
		return false, fmt.Errorf("line %d: format %s contradicts contentMediaType text/html, which is bound as a Go string", n.Line, f)
	}
	if _, ok := keys["x-go-type"]; !ok {
		return true, nil
	}
	if t := text("x-go-type"); t != "string" {
		return false, fmt.Errorf("line %d: x-go-type %q contradicts contentMediaType text/html, which is bound as a Go string", n.Line, t)
	}
	return false, nil
}
