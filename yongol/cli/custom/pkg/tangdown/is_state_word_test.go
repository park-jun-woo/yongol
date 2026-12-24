//ff:func feature=tangdown type=test control=sequence
//ff:what isStateWord — 비어 있거나 공백·화살표가 든 상태 이름을 거르는지 본다
package tangdown

import "testing"

func TestIsStateWord(t *testing.T) {
	if !isStateWord("published") {
		t.Error("published should be a state word")
	}
	if isStateWord("") || isStateWord("a b") || isStateWord("a\tb") || isStateWord("a→b") {
		t.Error("empty, blank or arrow words should not be state words")
	}
}
