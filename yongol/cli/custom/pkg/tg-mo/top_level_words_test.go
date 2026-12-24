//ff:func feature=tgmo type=test control=sequence
//ff:what topLevelWords — 괄호·따옴표 안은 빼고 소문자로
package tgmo

import "testing"

func TestTopLevelWords(t *testing.T) {
	w := topLevelWords(`SELECT COALESCE((SELECT email FROM users WHERE id = 1), 'from') AS "Where" Group`)
	if w["from"] || w["where"] || !w["select"] || !w["as"] || !w["group"] {
		t.Fatalf("words: %v", w)
	}
}
