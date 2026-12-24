//ff:func feature=cli type=test control=sequence
//ff:what printGrammar — 문법서를 그대로
package cli

import (
	"bytes"
	"testing"
)

func TestPrintGrammar(t *testing.T) {
	var b bytes.Buffer
	printGrammar(&b, findSSOT("hurl"))
	if b.String() != findSSOT("hurl").Grammar {
		t.Error("grammar differs")
	}
}
