//ff:func feature=manifest type=accessor control=sequence
//ff:what Effective.Mixed — 복합인지: 계약 종류를 둘 이상 선언했다
package manifest

// Mixed reports whether the project declares several kinds of contract,
// or AsyncAPI, which has no form of its own before them.
// Then every app holds one or more of them, and the path of each features
// op says which one it belongs to. With one kind the project behaves as
// it did before backend.controller took a list.
func (e *Effective) Mixed() bool {
	return len(e.Controllers) > 1 || e.Has(ControllerAsyncAPI)
}
