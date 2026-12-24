//ff:func feature=orchestrator type=util control=selection
//ff:what PathMode — manifest가 선언한 계약에서 features op path를 읽는 방식을 정한다
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// PathMode says how the op paths of a features catalog are read in a
// project with the settings eff. Every reader of a catalog that knows its
// manifest.yaml sets features.Document.Mode with it.
func PathMode(eff *manifest.Effective) features.Mode {
	switch {
	case eff.Mixed():
		return features.ModeMixed
	case eff.Has(manifest.ControllerOpenCLI):
		return features.ModeCLI
	default:
		return features.ModeHTTP
	}
}
