//ff:func feature=openapi type=rule control=iteration dimension=3
//ff:what checkTongmun — auth.type이 tongmun인 프로젝트에서 operation마다 통문 헤더 계약을 어긴 곳을 낸다(OAMFV-001)
package openapi

import (
	"maps"
	"slices"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkTongmun judges every operation of doc, whose server reads the
// caller from the headers of Tongmun (tongmunProblems, OAMFV-001). The
// diagnostics are at the operationId.
func checkTongmun(doc *Document) []diagnostic.Diagnostic {
	src := readSource(doc.File)
	var out []diagnostic.Diagnostic
	for _, key := range pathKeys(doc.T) {
		item := doc.T.Paths.Value(key)
		ops := item.Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			op := ops[method]
			pos := operationIDPos(doc.File, op)
			pos.Col = diagnostic.ByteCol(src, pos.Line, pos.Col)
			for _, msg := range tongmunProblems(item.Parameters, op) {
				out = append(out, diagnostic.Diagnostic{Pos: pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeKeySecurity, OperationID: op.OperationID, Message: "operation " + op.OperationID + " " + msg, Advice: "With backend.auth.type tongmun write security: [] and the parameter {name: X-Tongmun-Email, in: header, required: true, schema: {type: string}} in every operation"})
			}
		}
	}
	diagnostic.Sort(out)
	return out
}
