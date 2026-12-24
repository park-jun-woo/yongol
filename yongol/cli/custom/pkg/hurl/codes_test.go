//ff:func feature=hurl type=test control=iteration dimension=1
//ff:what codes — 파싱 코드 상수 전부가 진단 코드 규격(<두 글자><P|V|L>-<세 자리>)과 check 수준에 맞고 서로 겹치지 않는다
package hurl

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodes(t *testing.T) {
	seen := map[string]bool{}
	for _, code := range []string{CodeRead, CodeSyntax, CodeIgnoredInput, CodeFeatureFile} {
		if err := diagnostic.CheckCode(code, diagnostic.LevelCheck); err != nil || code[:2] != "HU" || seen[code] {
			t.Errorf("code %s: err %v, prefix %q, seen before %v", code, err, code[:2], seen[code])
		}
		seen[code] = true
	}
}
