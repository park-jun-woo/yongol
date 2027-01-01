//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what 언어 짝 — 같은 예제의 한국어(testdata/<p>)·영어(testdata/en/<p>) 표면이 같은 AST(위치 빼고), 같은 진단(열 빼고), 같은 판정 참조·전이·맥락 참조·host 참조를 내는지 본다
package tangdown

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPairTestdata(t *testing.T) {
	for _, p := range []string{"zenflow", "gozhip"} {
		ko, en := pairSet(t, "testdata/"+p, "ko"), pairSet(t, "testdata/en/"+p, "en")
		pairDocs(t, ko, en)
		got := pairString([]any{Check(en), en.Checks(), en.Transitions(), en.References(), en.HostRefs()})
		want := pairString([]any{Check(ko), ko.Checks(), ko.Transitions(), ko.References(), ko.HostRefs()})
		if pairNoCol(strings.ReplaceAll(got, filepath.FromSlash("testdata/en/"), filepath.FromSlash("testdata/"))) != pairNoCol(want) {
			t.Errorf("%s: outputs differ\nko %s\nen %s", p, want, got)
		}
	}
}
