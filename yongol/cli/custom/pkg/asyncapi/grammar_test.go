//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what Grammar — 문법서의 바른 예(ok 블록)가 모두 진단 없이 읽히고, 서버 문서와 클라이언트 선언이 다 있다
package asyncapi

import "testing"

func TestGrammar(t *testing.T) {
	roles := map[Role]int{}
	for name := range okBlocks(Grammar) {
		roles[grammarDoc(t, name).Role]++
	}
	if roles[RoleServer] < 2 || roles[RoleClient] < 1 {
		t.Errorf("roles of the ok blocks: %v", roles)
	}
}
