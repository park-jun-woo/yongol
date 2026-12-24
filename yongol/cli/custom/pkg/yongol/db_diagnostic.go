//ff:func feature=orchestrator type=util control=sequence
//ff:what dbDiagnostic — dbs/ 배치의 읽기 진단 하나(PGP-001, check, parse)
package yongol

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// dbDiagnostic is the read diagnostic (PGP-001) of the dbs/ layout at path.
func dbDiagnostic(path, message string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: schema.CodeRead, Message: message}
}
