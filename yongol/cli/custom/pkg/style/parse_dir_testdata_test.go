//ff:func feature=style type=test control=iteration dimension=1
//ff:what ParseDir·Check 통합 시험(testdata) — 네 앱 폴더 모두 파싱 진단 0, check 진단 0, lint는 기대한 그대로
package style

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseDirTestdata(t *testing.T) {
	cases := []struct {
		name string
		lint []string
	}{
		{"legacy-manual", []string{"CSL-004 37:98", "CSL-004 39:96"}},
		{"nisabit-design", nil},
		{"nisabit-v3", []string{"CSL-005 0:0"}},
		{"nisabit-web", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set, diags := ParseDir(filepath.Join("testdata", tc.name), Layout{})
			expectDiags(t, diags)
			got := Check(set)
			expectDiags(t, bdLevel(got, diagnostic.LevelCheck))
			expectDiags(t, bdLevel(got, diagnostic.LevelLint), tc.lint...)
			expectDiags(t, got, tc.lint...)
		})
	}
}
