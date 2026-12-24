//ff:func feature=tangdown type=test-helper control=iteration dimension=1
//ff:what grammarBlocks — 문법서의 표시 mark 코드 블록(```markdown ok <경로>, ok-en …)을 경로→본문으로 뽑는다
package tangdown

import (
	"strings"
	"testing"
)

// grammarBlocks returns the fenced blocks of doc whose info string has mark
// (ok: Korean surface, ok-en: English surface) as its second word, keyed by the third word (the path under specs). A
// block without a path, a repeated path or an unclosed fence fails t.
func grammarBlocks(t *testing.T, doc, mark string) map[string]string {
	t.Helper()
	out := map[string]string{}
	path, body, open := "", "", false
	for _, line := range strings.SplitAfter(doc, "\n") {
		words := strings.Fields(strings.TrimPrefix(line, "```"))
		switch {
		case open && strings.TrimSpace(line) == "```":
			out[path], open = body, false
		case open:
			body += line
		case !strings.HasPrefix(line, "```") || len(words) < 2 || words[1] != mark:
		case len(words) != 3 || out[words[2]] != "":
			t.Fatalf("%s block %q needs one new path", mark, strings.TrimSpace(line))
		default:
			path, body, open = words[2], "", true
		}
	}
	if open {
		t.Fatalf("%s block %s is not closed", mark, path)
	}
	return out
}
