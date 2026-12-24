//ff:func feature=hurl type=parser control=sequence
//ff:what parseError.message — "설명: 고칠 점" 꼴의 진단 메시지(이름 오류는 Did you mean 포함)
package hurl

import (
	"fmt"
	"strings"
)

// message renders the error as hurl does: "<description>: <fixme>", e.g.
// "Parsing method: the HTTP method <get> is not valid. Did you mean GET?".
func (e *parseError) message() string {
	t := errTexts[e.kind]
	fixme := t.fixme
	if strings.Contains(fixme, "%s") {
		fixme = fmt.Sprintf(fixme, e.arg)
	}
	if t.valid != nil {
		fixme += " " + didYouMean(t.valid, e.arg, t.dflt)
	}
	return t.desc + ": " + fixme
}
