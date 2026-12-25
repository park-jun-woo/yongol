//ff:type feature=cli type=model
//ff:what Funcs — TANGDOWN에서 사용할 검사·생성·문서 함수
package cli

import "github.com/tangine/tangine/go/pkg/tangine"

var Funcs = tangine.Registry{
	"CheckProject": {Fn: CheckProject, Usage: `
in:
  args: any
  query: any
out:
  checks: int64
`},
	"CheckSSOT": {Fn: CheckSSOT, Usage: `
in:
  name: string
  args: any
  query: any
out:
  checks: int64
`},
	"InspectGeneration": {Fn: InspectGeneration, Usage: `
in:
  args: any
  command: string
out:
  project: any
  checks: int64
  lints: int64
`},
	"RefuseGeneration": {Fn: RefuseGeneration, Usage: `
in:
  checks: int64
  lints: int64
  command: string
`},
	"Generate": {Fn: Generate, Usage: `
in:
  project: any
  args: any
`},
	"RejectCheck": {Fn: RejectCheck},
	"ExportManual": {Fn: ExportManual, Usage: `
in:
  args: any
  out: string
`},
	"Audit": {Fn: Audit, Usage: `
in:
  project: any
  args: any
  out: string
`},
	"InitProject": {Fn: InitProject, Usage: "in:\n  args: any\n"},
	"Import": {Fn: Import, Usage: `
in:
  args: any
`},
	"Explain": {Fn: Explain, Usage: `
in:
  args: any
`},
	"Overview":    {Fn: Overview},
	"ReportUsage": {Fn: ReportUsage, Usage: "in:\n  problem: any\n"},
	"Help": {Fn: Help, Usage: `
in:
  name: string
`},
	"Grammar": {Fn: Grammar, Usage: `
in:
  name: string
`},
	"Codes": {Fn: Codes, Usage: `
in:
  name: string
`},
}
