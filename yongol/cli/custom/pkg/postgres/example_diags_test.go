//ff:func feature=postgres type=test-helper control=sequence
//ff:what exampleDiags — 시험용: codes.yaml 예시 입력을 코드의 SSOT에 맞는 파서(PG는 ParseFile, MO는 ParseQueryFile)로 읽어 진단을 돌려준다
package postgres

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// exampleDiags parses src as one file of the SSOT the code belongs to:
// DDL for PG codes, a query file for MO codes.
func exampleDiags(code, src string) []diagnostic.Diagnostic {
	if strings.HasPrefix(code, "PG") {
		_, diags := ParseFile("example.sql", []byte(src))
		return diags
	}
	_, diags := ParseQueryFile("example.sql", []byte(src))
	return diags
}
