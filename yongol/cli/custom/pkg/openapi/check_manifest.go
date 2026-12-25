//ff:func feature=openapi type=rule control=iteration dimension=2
//ff:what CheckManifest — manifest에 backend.auth.api_key가 있거나 operation이 Bearer 키를 받으면 operation마다 생성 서버가 키를 받을 수 있는 보안 요구인지 본다(OAMFV-001). auth.type이 tongmun이면 대신 통문 헤더 계약을 본다(checkTongmun)
package openapi

import (
	"maps"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckManifest compares the security of every operation of doc with
// backend.auth.api_key of m (keyProblem, OAMFV-001). Without that block an
// apiKey scheme opens nothing to keys, the generated server asks for the
// token as before, and only an operation that takes bearer keys is judged:
// a user package looks those up. With backend.auth.type tongmun the
// operations are judged by checkTongmun instead. The diagnostics are at the operationId.
func CheckManifest(doc *Document, m *manifest.Manifest) []diagnostic.Diagnostic {
	if doc == nil || doc.T == nil {
		return nil
	}
	if m != nil && m.Backend.Auth != nil && m.Backend.Auth.Type == "tongmun" {
		return checkTongmun(doc)
	}
	src := readSource(doc.File)
	prefix := ""
	if m.APIKeys() != nil {
		prefix = m.APIKeys().Prefix
	}
	var out []diagnostic.Diagnostic
	for _, key := range pathKeys(doc.T) {
		ops := doc.T.Paths.Value(key).Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			keys := BearerKeys(doc.T, ops[method])
			if m.APIKeys() == nil && len(keys) == 0 {
				continue
			}
			if prefix == "" && len(keys) > 0 {
				prefix = keys[0]
			}
			msg, advice := keyProblem(KeyUseOf(doc.T, ops[method]))
			if msg == "" {
				msg, advice = bearerKeyProblem(keys, prefix)
			}
			if msg == "" {
				continue
			}
			pos := operationIDPos(doc.File, ops[method])
			pos.Col = diagnostic.ByteCol(src, pos.Line, pos.Col)
			out = append(out, diagnostic.Diagnostic{Pos: pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeKeySecurity, OperationID: ops[method].OperationID, Message: "operation " + ops[method].OperationID + " " + msg, Advice: advice})
		}
	}
	diagnostic.Sort(out)
	return out
}
