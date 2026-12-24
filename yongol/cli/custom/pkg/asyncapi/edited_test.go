//ff:func feature=asyncapi type=test-helper control=iteration dimension=1
//ff:what edited — baseDoc에서 (찾을 글, 바꿀 글) 쌍을 한 번씩 바꾼 원문. 찾을 글이 없으면 실패
package asyncapi

import (
	"strings"
	"testing"
)

func edited(t *testing.T, edits ...string) string {
	t.Helper()
	src := baseDoc
	for i := 0; i < len(edits); i += 2 {
		if !strings.Contains(src, edits[i]) {
			t.Fatalf("base document has no %q", edits[i])
		}
		src = strings.Replace(src, edits[i], edits[i+1], 1)
	}
	return src
}
