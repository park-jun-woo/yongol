//ff:func feature=openapi type=parser control=iteration dimension=1
//ff:what refDiagnostics — 실패한 $ref를 쓰는 곳마다 OAP-003 진단 하나(찾지 못하면 파일에 하나)
package openapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// refDiagnostics reports a $ref load error at every "$ref" key in the
// root file whose value is ref. When none is found there (the failing
// $ref sits in a referenced file) one diagnostic names the root file.
func refDiagnostics(path string, data []byte, ref, msg string) []diagnostic.Diagnostic {
	poss := refPositions(path, data, ref)
	if len(poss) == 0 {
		poss = []diagnostic.Pos{{File: path}}
	}
	diags := make([]diagnostic.Diagnostic, 0, len(poss))
	for _, p := range poss {
		diags = append(diags, diagnostic.Diagnostic{Pos: p, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeRef, Message: msg})
	}
	return diags
}
