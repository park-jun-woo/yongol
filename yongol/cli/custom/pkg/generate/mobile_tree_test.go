//ff:func feature=generate type=test-helper control=sequence
//ff:what mobileTree — targets와 files로 만든 명세를 새 산출물 폴더에 생성하고 산출물(상대 경로 → 내용)을 돌려준다
package generate

import (
	"path/filepath"
	"testing"
)

func mobileTree(t *testing.T, targets string, files map[string]string) map[string]string {
	t.Helper()
	arts := filepath.Join(t.TempDir(), "arts")
	if err := Generate(mobileSpecs(t, targets, files), arts); err != nil {
		t.Fatal(err)
	}
	return readTree(t, arts)
}
