//ff:type feature=ftmf type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(manifest, 모든 app의 features op 이름 집합)
package ftmf

import "github.com/park-jun-woo/yongol/pkg/manifest"

// input is what the rules read: the manifest document (with key
// positions) and the op names (operationIds) of the features catalogs of
// every app.
type input struct {
	Manifest *manifest.Document
	Ops      map[string]bool
	Unrouted map[string]bool // ops of a project with several contracts that have no HTTP path
}
