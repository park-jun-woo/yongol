//ff:func feature=style type=util control=selection
//ff:what buildDiag — 파일 전체에 대한 빌드 진단 하나(CSL-007는 lint, 나머지는 check)
package style

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// buildDiag is a whole-file build diagnostic. Only a skipped build
// (CSL-007) is lint.
func buildDiag(file, code, message string) diagnostic.Diagnostic {
	d := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: file}, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: code, Message: message}
	switch code {
	case CodeBuildSkipped:
		d.Level = diagnostic.LevelLint
		d.Advice = "install @tailwindcss/cli (npm install @tailwindcss/cli tailwindcss) and pass node_modules/.bin/tailwindcss"
	}
	return d
}
