//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what mergeFragments — CREATE TABLE 조각을 먼저 모으고 나머지 조각을 대상 테이블에 합친다
package postgres

import (
	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mergeFragments builds the tables: every CREATE TABLE first, then every
// other fragment appended to its table in source order. A later file may
// therefore ALTER or INSERT into a table an earlier-sorted file has not
// created yet.
func mergeFragments(frags []fragment) ([]schema.Table, []diagnostic.Diagnostic) {
	tables := map[string]*schema.Table{}
	var diags []diagnostic.Diagnostic
	for _, fr := range frags {
		if fr.create {
			diags = addTable(tables, fr.delta, diags)
		}
	}
	for _, fr := range frags {
		if fr.delta != nil && !fr.create {
			diags = mergeDelta(tables, fr.delta, diags)
		}
	}
	return finalizeTables(tables, diags)
}
