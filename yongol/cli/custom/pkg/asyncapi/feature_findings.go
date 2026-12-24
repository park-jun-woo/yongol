//ff:func feature=asyncapi type=rule control=selection
//ff:what featureFindings — ws path를 가진 features op 하나를 같은 이름의 receive 오퍼레이션, 서버의 공개 여부와 대조
package asyncapi

import (
	"fmt"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// featureFindings compares op, whose message path is path, with o, the
// receive operation of its name in doc (nil when there is none).
func featureFindings(doc *Document, o *Operation, op featureOp, path string, catalog *features.Document) []diagnostic.Diagnostic {
	at := catalog.Source.At(op.At + ".path")
	head := fmt.Sprintf("features op %q has the message path %q, but ", op.OperationID, path)
	switch {
	case doc == nil:
		return []diagnostic.Diagnostic{crossIssue(at, CodeFeature, op.OperationID, head+"its app has no api/asyncapi.yaml, or backend.controller does not declare asyncapi", "Write the AsyncAPI document and, when this app is the server, declare asyncapi in backend.controller of manifest.yaml; when it connects to the server of others, call Frames of yongol/async in a flow; or drop the path")}
	case !doc.HasMessages():
		return []diagnostic.Diagnostic{crossIssue(at, CodeFeature, op.OperationID, head+"the app's AsyncAPI document describes an outside broker, not a ws or wss server", "Declare a ws or wss server, or drop the path")}
	case o == nil:
		return []diagnostic.Diagnostic{crossIssue(at, CodeFeature, op.OperationID, head+"api/asyncapi.yaml has no receive operation of that name", "Add the operation, or fix the op name")}
	case strings.Join(strings.Fields(path), " ") != receivePath(o):
		return []diagnostic.Diagnostic{crossIssue(at, CodeFeature, op.OperationID, head+fmt.Sprintf("the operation is received at %s", o.Channel.Address), "Write "+receivePath(o))}
	case op.Public && len(doc.Servers[0].Security) > 0:
		return []diagnostic.Diagnostic{crossIssue(catalog.Source.At(op.At+".public"), CodeFeaturePublic, op.OperationID, fmt.Sprintf("features op %q is public: true, but the AsyncAPI server requires security", op.OperationID), "Drop public: true: the connection is authenticated before any message")}
	case !op.Public && len(doc.Servers[0].Security) == 0:
		return []diagnostic.Diagnostic{crossIssue(at, CodeFeaturePublic, op.OperationID, fmt.Sprintf("features op %q is not public, but the AsyncAPI server has no security", op.OperationID), "Declare security on the server, or write public: true on the op")}
	}
	return nil
}
