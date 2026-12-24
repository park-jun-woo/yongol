//ff:func feature=tangdown type=util control=sequence
//ff:what featuresPos — features 카탈로그 안 키 경로의 위치(출처가 없으면 영 위치)
package tangdown

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// featuresPos returns where key path was written in the catalog f, or
// the zero position when f carries no source.
func featuresPos(f *features.Document, path string) diagnostic.Pos {
	if f.Source == nil {
		return diagnostic.Pos{}
	}
	return f.Source.At(path)
}
