//ff:func feature=oatg type=util control=sequence
//ff:what seesUse — 업무가 그 읽기를 보는지: 같은 op 문서의 읽기, 또는 같은 폴더·자원 문서의 판정 쪽 읽기(다른 op 문서의 do 인자는 아니다)
package oatg

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// seesUse reports whether the read u counts for the endpoint e: a read of
// e's own operation documents, or a read of a document e may share cases
// with (a document of its folder, the TANGDOWN package, or a resource
// document) that is not a do argument of another operation's endpoint.
// Rules and cases are shared by name in a package, do arguments are not.
func seesUse(e endpoint, u use) bool {
	shared := u.Kind == tangdown.KindResource || u.Dir == e.Dir
	return u.Op == e.Op || (shared && (u.Op == nil || u.Site != siteArgument))
}
