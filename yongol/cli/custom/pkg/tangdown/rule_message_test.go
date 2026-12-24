//ff:func feature=tangdown type=test-helper control=iteration dimension=1
//ff:what ruleMessage — 탐지 결과 각각의 문구에 기대한 핵심어가 들어 있는지 본다
package tangdown

import (
	"strings"
	"testing"
)

// ruleMessage fails the test unless the i-th finding's message contains
// subs[i], for every given sub. Use it after expectLines.
func ruleMessage(t *testing.T, got []finding, subs ...string) {
	t.Helper()
	for i, sub := range subs {
		if i >= len(got) || !strings.Contains(got[i].Message, sub) {
			t.Errorf("finding %d: want message containing %q, got %+v", i, sub, got)
		}
	}
}
