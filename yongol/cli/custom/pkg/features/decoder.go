//ff:type feature=features type=parser
//ff:what decoder — yaml.Node 트리를 Document·Lock으로 옮기며 위치를 적고 진단을 모은다
package features

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// decoder walks a yaml.Node tree into Go values by their yaml tags. It
// records the position of every key path in src and collects one
// diagnostic per unreadable node instead of stopping at the first. data
// is the source text, used to turn yaml.v3 character columns into bytes.
type decoder struct {
	src   *Source
	data  []byte
	diags []diagnostic.Diagnostic
}
