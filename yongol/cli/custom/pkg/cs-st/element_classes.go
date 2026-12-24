//ff:func feature=csst type=util control=iteration dimension=1
//ff:what elementClasses — 요소들(stml이 문서 순으로 펼친 목록)의 class 이름을 이름 위치와 함께 모은다
package csst

import "github.com/park-jun-woo/stml"

// elementClasses collects the class names of els (a page's or layout's
// elements, already in document order), each at its own token, tagged
// with app.
func elementClasses(app string, els []*stml.Element) []classUse {
	var out []classUse
	for _, el := range els {
		out = append(out, classTokens(app, el)...)
	}
	return out
}
