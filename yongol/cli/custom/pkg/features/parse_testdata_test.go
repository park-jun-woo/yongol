//ff:func feature=features type=test control=iteration dimension=1
//ff:what 실제 파일 — testdata(레거시 예제를 바꾼 초안)는 parse 진단 0·check 수준 0이고, 진단과 해시가 매번 같다
package features

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseTestdata(t *testing.T) {
	files, _ := filepath.Glob("testdata/*.yaml")
	if len(files) == 0 {
		t.Fatal("no testdata")
	}
	for _, path := range files {
		doc, diags := ParseFile(path)
		expectDiags(t, diags)
		diags = Check(doc)
		if !diagnostic.Generable(diags) {
			t.Errorf("%s: check-level diagnostics %v", path, diags)
		}
		lock := Hash(doc)
		again, _ := ParseFile(path)
		if !slices.EqualFunc(Check(again), diags, diagnostic.Equal) || !maps.Equal(Hash(again).Features, lock.Features) || Hash(again).Hashes[FileName] != lock.Hashes[FileName] {
			t.Errorf("%s: diagnostics or hashes differ between runs", path)
		}
		expectDiags(t, VerifyLock(again, &lock))
	}
}
