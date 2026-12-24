//ff:func feature=features type=rule control=iteration dimension=1
//ff:what FTL-006 — 시작 상태(첫 상태)에서 전이를 따라 닿지 않는 상태가 있으면 lint
package features

// ft28UnreachableState finds a state no row can get into: not the initial
// state and not a next state of any reachable state. It is a lint, not a
// check: a state kept only for rows migrated in from elsewhere is possible,
// and a converted draft whose transitions are not yet known (every list
// empty) must still parse and pass.
func ft28UnreachableState(doc *Document) []finding {
	var out []finding
	for _, key := range sortedKeys(doc.Tables) {
		out = append(out, unreachableStates(key, doc.Tables[key])...)
	}
	return out
}
