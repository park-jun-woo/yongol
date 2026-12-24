//ff:func feature=cli type=command control=sequence
//ff:what printGrammar — SSOT의 문법서(패키지 GRAMMAR.md)를 그대로 찍는다
package cli

import (
	"fmt"
	"io"
)

// printGrammar prints the grammar of s as is.
func printGrammar(w io.Writer, s *ssot) {
	fmt.Fprint(w, s.Grammar)
}
