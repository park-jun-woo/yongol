//ff:func feature=stmf type=util control=iteration dimension=1
//ff:what collectElements — 요소 목록에서 토큰이 드는 op 호출(fetch·action·data-logout)과 action의 세션 쓰기를 appSite에 모은다
package stmf

import "github.com/park-jun-woo/stml"

// collectElements adds the protected calls of els (fetch and action
// operation names, data-logout names) and the session writes of their
// action data-out to a.
func collectElements(a *appSite, els []*stml.Element, protected map[string]bool) {
	for _, el := range els {
		if (el.Kind == stml.KindFetch || el.Kind == stml.KindAction) && protected[el.Name] {
			a.Protected = append(a.Protected, call{Op: el.Name, Pos: el.NamePos})
		}
		if el.Logout != nil && protected[el.Logout.Name] {
			a.Protected = append(a.Protected, call{Op: el.Logout.Name, Pos: el.Logout.Pos})
		}
		if el.Kind == stml.KindAction {
			a.Writes = append(a.Writes, sessionWrites(el.Out)...)
		}
	}
}
