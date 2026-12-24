//ff:func feature=cli type=test control=iteration dimension=1
//ff:what editedSpecs — 명세 묶음의 사본에 고침(파일, 찾을 글, 바꿀 글의 되풀이)을 적용한다. 찾을 글이 없으면 시험 실패
package cli

import (
	"maps"
	"strings"
	"testing"
)

func editedSpecs(t *testing.T, base map[string]string, edit []string) map[string]string {
	t.Helper()
	specs := maps.Clone(base)
	for ; len(edit) > 0; edit = edit[3:] {
		if !strings.Contains(specs[edit[0]], edit[1]) {
			t.Fatalf("%s has no %q", edit[0], edit[1])
		}
		specs[edit[0]] = strings.Replace(specs[edit[0]], edit[1], edit[2], 1)
	}
	return specs
}
