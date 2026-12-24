//ff:type feature=openapi type=model
//ff:what Level — 진단 수준(check는 생성을 막고 lint는 막지 않는다)
package openapi

// Level is the severity of a diagnostic. Check stops generation; lint is
// advice. Every parse diagnostic is LevelCheck.
type Level string

// Diagnostic levels.
const (
	LevelCheck Level = "check"
	LevelLint  Level = "lint"
)
