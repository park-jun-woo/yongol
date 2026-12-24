//ff:func feature=tangdown type=test control=sequence
//ff:what GRAMMAR.md의 ok 블록(한국어 표면)과 ok-en 블록(영어 표면)이 각각 그 언어로 파싱 진단·check 진단 없이 읽히는지 본다
package tangdown

import "testing"

func TestGrammar(t *testing.T) {
	grammarSurface(t, "ok", "ko")
	grammarSurface(t, "ok-en", "en")
}
