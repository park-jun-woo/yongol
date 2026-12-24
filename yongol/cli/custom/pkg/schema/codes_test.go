//ff:func feature=schema type=test control=iteration dimension=1
//ff:what codes — DDL(PG)·쿼리(MO) 진단 코드 상수 전부가 진단 코드 규격과 글자별 수준(P·V check, L lint)에 맞고, SSOT 접두사가 맞으며 서로 겹치지 않는다
package schema

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCodes(t *testing.T) {
	cases := []struct{ ssot, code string }{
		{"PG", CodeRead}, {"PG", CodeSyntax}, {"PG", CodeUnsupportedStatement}, {"PG", CodeUnsupportedClause},
		{"PG", CodeUnknownTable}, {"PG", CodeUnknownColumn}, {"PG", CodeDuplicateTable}, {"PG", CodeDuplicateColumn},
		{"PG", CodeDuplicatePrimaryKey}, {"PG", CodeSeveralDatabases}, {"PG", CodeUnknownAnnotation}, {"PG", CodeAnnotationArgs},
		{"PG", CodeMisplacedAnnotation}, {"PG", CodeOrphanAnnotation},
		{"PG", CodeInsertNoSentinel}, {"PG", CodeSentinelNoConflict}, {"PG", CodeColumnNullability}, {"PG", CodeZeroDefaultNoRow},
		{"PG", CodeDataMigrationMissing}, {"PG", CodeSQLCPackage}, {"PG", CodeSQLCMissing}, {"PG", CodeSensitiveName}, {"PG", CodeSQLCSchema}, {"PG", CodeSQLCQueries},
		{"MO", CodeQueryRead}, {"MO", CodeQuerySyntax}, {"MO", CodeQueryNoName}, {"MO", CodeQueryName},
		{"MO", CodeQueryUnknownCmd}, {"MO", CodeQueryUnsupported}, {"MO", CodeQueryParam},
		{"MO", CodeQueryNoSemicolon}, {"MO", CodeQueryUnsupportedClause}, {"MO", CodeQueryRootFile}, {"MO", CodeQueryNestedDir},
		{"MO", CodeQueryStrayFile}, {"MO", CodeQueryDuplicate}, {"MO", CodeQueryNoWhere}, {"MO", CodeQueryNameCase},
		{"MO", CodeQueryExecRows}, {"MO", CodeQueryTimeText}, {"MO", CodeQueryPositional}, {"MO", CodeQueryNoLimit},
	}
	seen := map[string]bool{}
	for _, c := range cases {
		level, _ := diagnostic.CodeLevel(c.code)
		if err := diagnostic.CheckCode(c.code, level); err != nil || c.code[:2] != c.ssot || seen[c.code] {
			t.Errorf("code %s: err %v, want prefix %s, seen before %v", c.code, err, c.ssot, seen[c.code])
		}
		seen[c.code] = true
	}
}
