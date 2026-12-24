//ff:func feature=cli type=util control=iteration dimension=1
//ff:what appFeatures — ParseAll이 읽은 app별 features 문서(app 이름 → 문서). 문서가 하나도 없으면 nil
package cli

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/yongol"
)

// appFeatures maps every app that has a features document to it, as
// ftmf.Check wants them (the manifest is shared, so its op keys are
// compared with the ops of every app). A project with no document gives
// nil.
func appFeatures(fs *yongol.Fullstack) map[string]*features.Document {
	var out map[string]*features.Document
	for name, a := range fs.Apps {
		if a == nil || a.Features == nil {
			continue
		}
		if out == nil {
			out = map[string]*features.Document{}
		}
		out[name] = a.Features
	}
	return out
}
