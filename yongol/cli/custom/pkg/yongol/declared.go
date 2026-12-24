//ff:func feature=orchestrator type=util control=sequence
//ff:what declared — manifest가 파싱되었으면 그 선언, 아니면 빈 선언(Resolve가 기본값을 준다)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// declared returns what manifest.yaml declares when it parsed without a
// check-level diagnostic, else an empty manifest: the other SSOTs are
// then read at their default places, as the single-SSOT checks do (the
// manifest's own problems are its diagnostics).
func declared(doc *manifest.Document, diags []diagnostic.Diagnostic) *manifest.Manifest {
	if doc != nil && doc.Manifest != nil && diagnostic.Generable(diags) {
		return doc.Manifest
	}
	return &manifest.Manifest{}
}
