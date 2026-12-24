//ff:func feature=asyncapi type=test control=iteration dimension=1
//ff:what Grammar — 문법서가 부분집합이 받는 키와 모든 진단 코드(파일 읽기 AAP-001 제외)를 말한다
package asyncapi

import (
	"slices"
	"strings"
	"testing"
)

func TestGrammarCodes(t *testing.T) {
	for _, c := range CodeInfos() {
		if c.Code != CodeRead && !strings.Contains(Grammar, c.Code) {
			t.Errorf("GRAMMAR.md does not mention %s", c.Code)
		}
	}
	for kind, keys := range fields {
		if missing := slices.IndexFunc(keys, func(key string) bool { return !strings.Contains(Grammar, key) }); missing >= 0 {
			t.Errorf("GRAMMAR.md does not name the %s key %s", kind, keys[missing])
		}
	}
}
