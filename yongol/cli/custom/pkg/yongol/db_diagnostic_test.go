//ff:func feature=orchestrator type=test control=sequence
//ff:what dbDiagnostic 시험 — PGP-001, check, parse, 경로와 메시지
package yongol

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDBDiagnostic(t *testing.T) {
	d := dbDiagnostic("specs/dbs/x.sql", "not a folder")
	if d.Code != schema.CodeRead || d.Level != diagnostic.LevelCheck || d.Phase != diagnostic.PhaseParse || d.Pos.File != "specs/dbs/x.sql" || d.Message != "not a folder" {
		t.Fatalf("%+v", d)
	}
}
