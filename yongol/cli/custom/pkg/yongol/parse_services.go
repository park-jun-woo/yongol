//ff:func feature=orchestrator type=util control=sequence
//ff:what parseServices — app 폴더의 services/ TANGDOWN 문서를 manifest backend.tangdown 언어로 읽는다. 언어가 없으면(manifest 없음 MFP-001, 키 없음 MFV-060) 읽지 않는다
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// parseServices reads <appDir>/services with tangdown.ParseDir in the
// surface language backend.tangdown of m. There is no default: when the
// language is unknown — no manifest (MFP-001), a manifest that does not
// parse, or the key unwritten or empty (MFV-060 of the manifest check) —
// no TANGDOWN is read and the services are nil; those manifest diagnostics
// say why.
func parseServices(appDir string, m *manifest.Manifest) (*tangdown.Set, []diagnostic.Diagnostic) {
	if m.Backend.Tangdown == "" {
		return nil, nil
	}
	s, ds := tangdown.ParseDir(appDir, m.Backend.Tangdown)
	cli := manifest.Resolve(m).Only(manifest.ControllerOpenCLI)
	for _, d := range s.Docs {
		d.OpenCLI = cli
	}
	return s, ds
}
