//ff:func feature=postgres type=test control=iteration dimension=1
//ff:what newDiagnostic — 위치·코드·메시지를 그대로 담고 P 코드는 parse 단계·check, V 코드는 validate·check, L 코드는 validate·lint로 채우는지
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestNewDiagnostic(t *testing.T) {
	pos := diagnostic.Pos{File: "a.sql", Line: 3, Col: 7}
	cases := []struct {
		code  string
		phase diagnostic.Phase
		level diagnostic.Level
	}{
		{schema.CodeSyntax, diagnostic.PhaseParse, diagnostic.LevelCheck},
		{schema.CodeQueryRead, diagnostic.PhaseParse, diagnostic.LevelCheck},
		{schema.CodeUnknownTable, diagnostic.PhaseValidate, diagnostic.LevelCheck},
		{schema.CodeQueryDuplicate, diagnostic.PhaseValidate, diagnostic.LevelCheck},
		{schema.CodeSensitiveName, diagnostic.PhaseValidate, diagnostic.LevelLint},
		{schema.CodeQueryNoLimit, diagnostic.PhaseValidate, diagnostic.LevelLint},
	}
	for _, tc := range cases {
		got := newDiagnostic(pos, tc.code, "msg "+tc.code)
		want := diagnostic.Diagnostic{Pos: pos, Phase: tc.phase, Level: tc.level, Code: tc.code, Message: "msg " + tc.code}
		if !diagnostic.Equal(got, want) {
			t.Errorf("newDiagnostic(%s) = %+v, want %+v", tc.code, got, want)
		}
		if level, _ := diagnostic.CodeLevel(tc.code); got.Level != level {
			t.Errorf("%s: Level %q disagrees with CodeLevel %q", tc.code, got.Level, level)
		}
	}
}
