//ff:func feature=orchestrator type=util control=sequence
//ff:what asyncClientAt — app 폴더의 api/asyncapi.yaml이 ws·wss 클라이언트 계약인지. 읽다 진단이 난 문서도 센다
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// asyncClientAt reports whether the app folder dir holds the contract of a
// client. One with diagnostics counts, so that they are not joined by some
// about the paths of its operations.
func asyncClientAt(dir string) bool {
	path := filepath.Join(dir, filepath.FromSlash(manifest.AppAsyncAPI))
	if presenceOf(path) == SSOTAbsent {
		return false
	}
	doc, ds := asyncapi.ParseClientFile(path)
	return doc != nil || len(ds) > 0
}
