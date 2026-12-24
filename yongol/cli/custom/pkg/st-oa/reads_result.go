//ff:func feature=stoa type=rule control=sequence
//ff:what readsResult — 중첩 prop을 포함해 결과 키 참조 검사
package stoa

import "github.com/park-jun-woo/stml"

func readsResult(v stml.Value, keys map[string]bool) bool {
	if v.Ref != nil && len(v.Ref.Path) > 0 {
		return keys[v.Ref.Path[0]]
	}
	for _, e := range v.Object {
		if readsResult(e.Value, keys) {
			return true
		}
	}
	for _, item := range v.Array {
		if readsResult(item, keys) {
			return true
		}
	}
	return false
}
