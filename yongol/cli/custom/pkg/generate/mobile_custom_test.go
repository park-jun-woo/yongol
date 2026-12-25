//ff:func feature=generate type=test control=iteration dimension=1
//ff:what TestMobileCustom — custom/<플랫폼>의 소스만 상대 경로와 내용 그대로 그 플랫폼 모듈의 custom/에 복사되고 다른 플랫폼에는 나오지 않으며, 두 번 생성해도 결과가 같고 원본이 그대로인지 확인한다
package generate

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMobileCustom(t *testing.T) {
	fs := mobileSpecs(t, "android, ios", mobileCustomFiles)
	before := readTree(t, fs.SpecsDir)
	first, second := filepath.Join(t.TempDir(), "one"), filepath.Join(t.TempDir(), "two")
	for _, arts := range []string{first, second} {
		if err := Generate(fs, arts); err != nil {
			t.Fatal(err)
		}
		if !maps.Equal(readTree(t, fs.SpecsDir), before) {
			t.Fatal("Generate changed the specs")
		}
	}
	got, again := readTree(t, first), readTree(t, second)
	if !maps.Equal(got, again) {
		diff := slices.DeleteFunc(slices.Sorted(maps.Keys(got)), func(p string) bool { return again[p] == got[p] })
		t.Errorf("the second generation differs: %d and %d files, changed %v", len(got), len(again), diff)
	}
	for platform, ext := range map[string]string{"android": ".kt", "ios": ".swift"} {
		want := mobileBelow(mobileCustomFiles, "phone/custom/"+platform+"/")
		maps.DeleteFunc(want, func(path, _ string) bool { return filepath.Ext(path) != ext })
		if copied := mobileBelow(got, platform+"/phone/custom/"); len(want) != 2 || !maps.Equal(copied, want) {
			t.Errorf("%s custom: %q, want %q", platform, copied, want)
		}
		if other := slices.DeleteFunc(slices.Sorted(maps.Keys(mobileBelow(got, platform+"/"))), func(p string) bool {
			return !strings.HasSuffix(p, ".kt") && !strings.HasSuffix(p, ".swift") || strings.HasSuffix(p, ext)
		}); len(other) > 0 {
			t.Errorf("%s has sources of the other platform: %v", platform, other)
		}
	}
}
