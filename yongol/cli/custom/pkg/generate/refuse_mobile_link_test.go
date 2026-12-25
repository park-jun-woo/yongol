//ff:func feature=generate type=test-helper control=sequence
//ff:what refuseMobileLink — phone/custom/<link>를 명세 밖 target으로 가는 심볼릭 링크로 두면 Generate가 오류를 내고 링크 밖의 내용을 산출물에 남기지 않는지 본다
package generate

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func refuseMobileLink(t *testing.T, platform, link, target string) {
	t.Helper()
	const secret = "OUTSIDE_OF_THE_SPECS"
	outside := writeTree(t, map[string]string{"Out.kt": "// " + secret + "\n", "Out.swift": "// " + secret + "\n"})
	fs, arts := mobileSpecs(t, platform, nil), t.TempDir()
	path := filepath.Join(fs.SpecsDir, "phone", "custom", filepath.FromSlash(link))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, target), path); err != nil {
		t.Fatal(err)
	}
	if err := Generate(fs, arts); err == nil {
		t.Error("a symbolic link was accepted")
	}
	if strings.Contains(strings.Join(slices.Collect(maps.Values(readTree(t, arts))), "\n"), secret) {
		t.Error("the artifacts hold the content behind the link")
	}
}
