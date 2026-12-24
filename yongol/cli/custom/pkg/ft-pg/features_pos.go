//ff:func feature=ftpg type=util control=selection
//ff:what featuresPos — features 카탈로그에서 키 경로의 위치(원문 기록이 없으면 빈 위치)
package ftpg

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// featuresPos returns where key path p was written in f (Source.At: the
// nearest written ancestor when p was not), or the zero position when f
// carries no source.
func featuresPos(f *features.Document, p string) diagnostic.Pos {
	if f.Source == nil {
		return diagnostic.Pos{}
	}
	return f.Source.At(p)
}
