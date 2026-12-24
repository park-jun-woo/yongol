//ff:func feature=manifest type=accessor control=sequence
//ff:what Effective.Has — 프로젝트가 그 종류의 계약을 선언했는지
package manifest

import "slices"

// Has reports whether the project declares contracts of kind
// (ControllerOpenAPI, ControllerOpenCLI, ControllerAsyncAPI).
func (e *Effective) Has(kind string) bool {
	return slices.Contains(e.Controllers, kind)
}
