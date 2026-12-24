//ff:func feature=style type=test control=iteration dimension=1
//ff:what buildDiag 시험 — CSL-007만 lint이고 조언이 붙으며, 나머지 빌드 진단은 check·파일 전체 위치
package style

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestBuildDiag(t *testing.T) {
	cases := []struct {
		code   string
		level  diagnostic.Level
		advice string
	}{
		{CodeBuildSkipped, diagnostic.LevelLint, "npm install @tailwindcss/cli"},
		{CodeBuildUtility, diagnostic.LevelCheck, ""},
		{CodeBuildFailed, diagnostic.LevelCheck, ""},
		{CodeBuildRun, diagnostic.LevelCheck, ""},
	}
	for _, tc := range cases {
		d := buildDiag("specs/style.css", tc.code, "msg")
		want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "specs/style.css"}, Phase: diagnostic.PhaseValidate, Level: tc.level, Code: tc.code, Message: "msg", Advice: d.Advice}
		if !diagnostic.Equal(d, want) || d.Line != 0 || d.Col != 0 || (d.Advice == "") != (tc.advice == "") || !strings.Contains(d.Advice, tc.advice) {
			t.Errorf("%s: got %+v", tc.code, d)
		}
	}
}
