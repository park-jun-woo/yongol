//ff:type feature=asyncapi type=model
//ff:what Property — payload의 최상위 속성 하나(이름, kebab 키, 필수 여부, 형, format, const)
package asyncapi

import (
	"encoding/json"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
	"gopkg.in/yaml.v3"
)

// Property is one top-level property of a payload. A property schema that
// is a $ref is described by its target.
type Property struct {
	Name     string // as in the JSON object
	Key      string // kebab-case context key (occurred_at → occurred-at), unique in the payload
	Required bool
	Types    []string        // JSON Schema type, one or more names; nil when not written
	Format   string          // JSON Schema format; "" when not written
	Const    json.RawMessage // JSON of the const value; nil without const
	Pos      diagnostic.Pos  // the property key

	node *yaml.Node // the property schema after following $ref
}
