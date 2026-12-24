//ff:func feature=tangdown type=test-helper control=iteration dimension=1
//ff:what pairCodes — src를 locale로 파싱해 legacyDocument 진단을 "줄:코드 " 이어 붙인 문자열로 돌려준다
package tangdown

import (
	"fmt"
	"testing"
)

// pairCodes parses src at path as kind in locale and returns its
// legacyDocument diagnostics as "line:code " joined. A parse diagnostic
// fails t.
func pairCodes(t *testing.T, path string, kind Kind, src, locale string) string {
	t.Helper()
	d, diags := Parse(path, []byte(src), kind, locale)
	if len(diags) != 0 {
		t.Fatalf("%s %s: parse %v", path, locale, diags)
	}
	out := ""
	for _, x := range legacyDocument(d) {
		out += fmt.Sprintf("%d:%s ", x.Line, x.Code)
	}
	return out
}
