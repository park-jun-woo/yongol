//ff:func feature=cli type=util control=sequence
//ff:what specsManifest — specs 폴더의 manifest.yaml 결정. 없거나 파싱되지 않으면 빈 Manifest(기본값으로 읽힌다)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// specsManifest returns what the manifest.yaml of the specs directory dir
// declares. Without a manifest that parses it is empty, so manifest.Resolve
// gives the defaults; the manifest's own problems are for
// `yongl manifest check`.
func specsManifest(dir string) *manifest.Manifest {
	if doc, diags := manifest.ParseDir(dir); doc != nil && diagnostic.Generable(diags) {
		return doc.Manifest
	}
	return &manifest.Manifest{}
}
