//ff:func feature=features type=util control=iteration dimension=1
//ff:what requiredOps — op마다 op·path·desc와 진단 항목의 필수 값을 검사한다
package features

import "slices"

// requiredOps reports every op whose op, path or desc is empty.
func requiredOps(doc *Document) []finding {
	var out []finding
	for _, r := range opRefs(doc) {
		out = append(out, requiredValues(r.Path, "op", slices.Concat([][2]string{{"op", r.Op.OperationID}}, pathFields(r.Op), [][2]string{{"desc", r.Op.Desc}})...)...)
		out = append(out, requiredDiagnostics(doc.Source, r)...)
	}
	return out
}
