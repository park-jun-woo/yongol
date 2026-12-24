//ff:type feature=asyncapi type=model
//ff:what CorrelationID — correlationId.location이 가리키는 payload 최상위 속성
package asyncapi

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"
	"gopkg.in/yaml.v3"
)

// CorrelationID names the payload property that pairs a request with its
// answer.
type CorrelationID struct {
	Property string         // property name in the JSON object
	Pos      diagnostic.Pos // the location value

	node *yaml.Node
}
