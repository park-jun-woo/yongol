//ff:func feature=orchestrator type=util control=selection
//ff:what addHostDiagnostic — 외부 모듈과 앱의 Go 호스트에 같은 패키지·레지스트리 계약을 적용한다
package yongol

import (
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func (fs *Fullstack) addHostDiagnostic(d diagnostic.Diagnostic) {
	switch d.Code {
	case custom.CodeRead, custom.CodeSyntax, custom.CodePackageName, custom.CodePackageMain, custom.CodeDuplicate, custom.CodeFuncsLiteral, custom.CodeFuncsEntry, custom.CodeFuncsUsage:
		fs.ParseDiagnostics = append(fs.ParseDiagnostics, d)
	}
}
