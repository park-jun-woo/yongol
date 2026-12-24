//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what traceNode — trace에서 종류·이름으로 노드 항목을 찾는다
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// traceNode finds the entry of the node with the given kind and name.
func traceNode(trace []tangine.TraceEntry, kind, name string) (tangine.TraceEntry, bool) {
	for _, e := range trace {
		if n := nodeOf(e.Backing); n.Kind == kind && n.Name == name {
			return e, true
		}
	}
	return tangine.TraceEntry{}, false
}
