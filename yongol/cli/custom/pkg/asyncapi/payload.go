//ff:type feature=asyncapi type=model
//ff:what Payload — 메시지 payload의 스키마(원문, 스스로 완결된 스키마, 최상위 속성)
package asyncapi

import (
	"encoding/json"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
	"gopkg.in/yaml.v3"
)

// Payload is the schema of a message payload, always of type object.
type Payload struct {
	Source     json.RawMessage // as written, $ref included
	Schema     json.RawMessage // complete draft-07 schema: every $ref points into its own definitions
	Properties []Property      // top-level properties in file order
	Pos        diagnostic.Pos  // the payload key

	node *yaml.Node // as written
	root *yaml.Node // the schema node after following $ref
}
