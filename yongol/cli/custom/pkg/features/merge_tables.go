//ff:func feature=features type=parser control=iteration dimension=1
//ff:what mergeTables — 파일 하나의 테이블을 합친 Document에 더한다. 이미 있는 테이블은 FTP-005(두 위치)로 알리고 버린다
package features

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mergeTables adds the tables of part to doc in key order. A table is
// defined in one place only: one doc already has is reported at part's
// key (FTP-005, naming the first definition) and dropped. It returns the
// dropped table keys, whose positions must not be merged.
func mergeTables(doc, part *Document) (map[string]bool, []diagnostic.Diagnostic) {
	dups := map[string]bool{}
	var diags []diagnostic.Diagnostic
	if len(part.Tables) == 0 {
		return dups, diags
	}
	if doc.Tables == nil {
		doc.Tables = map[string]Table{}
	}
	declared := keyPresent(doc.Tables)
	for _, key := range sortedKeys(part.Tables) {
		if declared(key) {
			at := part.Source.At("tables." + key)
			diags = append(diags, diagnostic.Diagnostic{Pos: at, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeDuplicate, Message: fmt.Sprintf("table %q is defined twice (first at %s)", key, posRef(doc.Source.At("tables."+key), at)), Advice: "define each table in one file; features in other files may still use it"})
			dups[key] = true
			continue
		}
		doc.Tables[key] = part.Tables[key]
	}
	return dups, diags
}
