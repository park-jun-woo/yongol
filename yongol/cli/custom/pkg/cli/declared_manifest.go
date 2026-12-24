//ff:func feature=cli type=util control=sequence
//ff:what declaredManifest — 읽힌 manifest의 선언(없으면 nil)
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func declaredManifest(fs *yongol.Fullstack) *manifest.Manifest {
	if fs.Manifest == nil {
		return nil
	}
	return fs.Manifest.Manifest
}
