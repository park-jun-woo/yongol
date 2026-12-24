//ff:type feature=cli type=model
//ff:what Host operation contract used by generated checks.
package ground

import "github.com/tangine/tangine/go/pkg/tangine"

var Funcs = tangine.Registry{
	"Sort": {Fn: Sort, Usage: `
in:
  output: any
`},
	"Emit": {Fn: Emit, Usage: `
in:
  finding: any
  output: any
`},
	"Detect": {Fn: Detect, Usage: `
in:
  detector: any
out:
  findings: any
`},
	"Apply": {Fn: Apply, Usage: `
in:
  action: any
`},
}
