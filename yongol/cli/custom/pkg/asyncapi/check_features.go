//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what CheckFeatures — receive 오퍼레이션과 features의 ws op를 이름·주소로 양방향 대조하고(FTAAV-001) 공개 여부를 서버 security와 대조(FTAAV-002)
package asyncapi

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckFeatures compares the receive operations of doc with the ops of
// catalog that have a message path (features.DoorWS), both ways; ops of
// another door are the business of their own contract. A nil doc is an app
// without api/asyncapi.yaml and a client document receives nothing from
// this app's callers: every op with a message path is then reported.
func CheckFeatures(doc *Document, catalog *features.Document) []diagnostic.Diagnostic {
	receives := map[string]*Operation{}
	if doc != nil && doc.IsServer() {
		for _, o := range doc.Receives() {
			receives[o.Key] = o
		}
	}
	named := map[string]bool{}
	var out []diagnostic.Diagnostic
	for _, op := range featureOps(catalog) {
		path, ok := catalog.PathAt(op.Op, features.DoorWS)
		if !ok {
			continue
		}
		named[op.OperationID] = true
		out = append(out, featureFindings(doc, receives[op.OperationID], op, path, catalog)...)
	}
	for _, key := range receiveKeys(doc) {
		if !named[key] {
			o := receives[key]
			out = append(out, crossIssue(o.Pos, CodeFeature, key, fmt.Sprintf("receive operation %s has no features op %q with the path %q", key, key, receivePath(o)), "Add the path to the op of that name in features.yaml"))
		}
	}
	return out
}
