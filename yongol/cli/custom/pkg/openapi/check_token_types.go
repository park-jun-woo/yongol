//ff:func feature=openapi type=rule control=iteration dimension=3
//ff:what CheckTokenTypes — 2단계 인증을 켠 프로젝트에서 제한 토큰을 받는 op의 security가 비어 있으면 OAV-009
package openapi

import (
	"fmt"
	"maps"
	"slices"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckTokenTypes checks the documents of a project with two-factor login
// on (manifest backend.auth.mfa), keyed by app name (ParseApps): an
// operation that takes a restricted token (x-yongol-token-type mfa_pending
// or mfa_setup) needs a token, so its effective security is not empty
// (OAV-009). A nil document or one without a model is skipped.
func CheckTokenTypes(docs map[string]*Document) []diagnostic.Diagnostic {
	var diags []diagnostic.Diagnostic
	for _, app := range slices.Sorted(maps.Keys(docs)) {
		doc := docs[app]
		if doc == nil || doc.T == nil {
			continue
		}
		src := readSource(doc.File)
		for _, key := range pathKeys(doc.T) {
			ops := doc.T.Paths.Value(key).Operations()
			for _, method := range slices.Sorted(maps.Keys(ops)) {
				if !openRestricted(doc.T, ops[method]) {
					continue
				}
				pos := tokenTypePos(doc.File, ops[method])
				pos.Col = diagnostic.ByteCol(src, pos.Line, pos.Col)
				diags = append(diags, diagnostic.Diagnostic{
					Pos: pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeTokenType,
					Message: fmt.Sprintf("%s %s takes a %v token, but its security is empty: it runs without one", method, key, ops[method].Extensions[tokenTypeKey]),
					Advice:  "Give the operation the bearer security scheme, or remove x-yongol-token-type",
				})
			}
		}
	}
	diagnostic.Sort(diags)
	return diags
}
