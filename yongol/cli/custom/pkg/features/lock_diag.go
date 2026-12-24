//ff:func feature=features type=util control=sequence
//ff:what lockDiag — 키 경로 위치에 잠금 진단(check) 하나를 만든다
package features

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// lockDiag builds a check-level lock diagnostic at path of doc.
func lockDiag(doc *Document, path, code, msg string) diagnostic.Diagnostic {
	return diagnostic.Diagnostic{Pos: doc.Source.At(path), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: code, Message: msg, Advice: "Review the change in the GUI and approve it to update " + LockName}
}
