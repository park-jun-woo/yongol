//ff:func feature=features type=helper control=sequence
//ff:what pathListFinding — 목록으로 적을 수 없는 op path의 발견(계약이 하나인 프로젝트, 또는 둘보다 적은 목록)
package features

import "fmt"

// pathListFinding says why the path list of r as a whole is rejected.
func pathListFinding(doc *Document, r opRef) finding {
	if doc.Mode != ModeMixed {
		return finding{Path: r.Path + ".path", Message: fmt.Sprintf("op %q lists its paths, but the project declares one contract", r.Op.OperationID), Advice: "Write path as one string, or declare every contract in manifest.yaml (backend.controller: a list such as [openapi, opencli])"}
	}
	return finding{Path: r.Path + ".path", Message: fmt.Sprintf("op %q lists fewer than two paths (%d)", r.Op.OperationID, len(r.Op.PathList)), Advice: "Write the one path as a string"}
}
