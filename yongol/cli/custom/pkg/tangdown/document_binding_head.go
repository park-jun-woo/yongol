//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=sequence
//ff:what bindingHead — 목록 첫 원소 "별칭.함수"를 가른다(별칭이 Go·yongol·사용자 코드 참조가 아니면 false)
package tangdown

import "strings"

// bindingHead splits the first element of a definition list as
// "alias.Func". It is a binding head only when alias is declared in d with
// a Go, yongol or user code (internal/<path>) path; any other list is a criteria list.
func (d *Document) bindingHead(s string) (string, string, bool) {
	alias, fn, ok := strings.Cut(s, ".")
	if !ok {
		return "", "", false
	}
	p, declared := d.seePath(alias)
	cls := pathClass(p)
	return alias, fn, declared && (cls == classGo || cls == classYongol || cls == classUser)
}
