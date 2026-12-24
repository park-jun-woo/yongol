//ff:func feature=cli type=parser control=iteration dimension=1
//ff:what specsDatabases — specs 폴더의 모든 DB 폴더(dbs/<이름>/)를 ParseAll로 읽어 접두사(PG·MO) 진단만. 그 SSOT 자리가 없으면 code 진단 하나
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// specsDatabases checks every database folder dbs/<name>/ of the specs
// folder specs as yongl check reads them (yongol.ParseAll: DDL and
// models/ per database, query names unique across databases) and returns
// the diagnostics whose code has the SSOT prefix prefix (PG for DDL, MO
// for Models; hasAnyPrefix, so a cross code such as MOPGV-001 is
// neither). When the SSOT kind is absent (no dbs/, or no database has a
// models/) the result is one diagnostic code at specs/dbs saying missing.
func specsDatabases(specs, prefix string, kind yongol.SSOTKind, code, missing string) []diagnostic.Diagnostic {
	fs := yongol.ParseAll(specs)
	if fs.Presences[kind] == yongol.SSOTAbsent {
		return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: filepath.Join(specs, "dbs")}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: code, Message: missing}}
	}
	var out []diagnostic.Diagnostic
	for _, d := range fs.ParseDiagnostics {
		if hasAnyPrefix(d.Code, []string{prefix}) {
			out = append(out, d)
		}
	}
	return out
}
