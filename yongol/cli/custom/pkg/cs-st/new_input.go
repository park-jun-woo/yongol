//ff:func feature=csst type=util control=iteration dimension=1
//ff:what newInput — 앱 시트와 앱 이름별 STML 사이트(class, 컴포넌트 구현 글)를 규칙 입력으로 펼친다(nil 사이트는 건너뛴다)
package csst

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/style"
)

// newInput flattens the app's sheet and the sites into the rule input, in
// app name order. A nil site is skipped and not counted.
func newInput(sheet *style.Sheet, sites map[string]*stml.Site) *input {
	in := &input{Tokens: sheet.Tokens, Components: sheet.Components}
	for _, app := range slices.Sorted(maps.Keys(sites)) {
		if sites[app] == nil {
			continue
		}
		in.Sites++
		in.Uses = append(in.Uses, siteClasses(app, sites[app])...)
		in.Sources = append(in.Sources, siteSources(sites[app])...)
	}
	return in
}
