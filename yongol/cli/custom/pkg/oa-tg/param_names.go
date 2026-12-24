//ff:func feature=oatg type=util control=iteration dimension=1
//ff:what paramNames — 경로 항목과 operation의 매개변수 이름(withPath가 거짓이면 경로 매개변수는 뺀다)
package oatg

import "slices"

// paramNames returns the names of the parameters of o's path item and of
// o itself, in that order; path parameters only when withPath is true
// (request holds them, query does not). Unresolved references are
// skipped.
func paramNames(o operation, withPath bool) []string {
	refs := o.Op.Parameters
	if o.Item != nil {
		refs = slices.Concat(o.Item.Parameters, refs)
	}
	var out []string
	for _, p := range refs {
		if p == nil || p.Value == nil || (p.Value.In == "path" && !withPath) {
			continue
		}
		out = append(out, p.Value.Name)
	}
	return out
}
