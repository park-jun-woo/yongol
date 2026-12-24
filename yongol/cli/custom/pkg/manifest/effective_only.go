//ff:func feature=manifest type=accessor control=sequence
//ff:what Effective.Only — 프로젝트가 선언한 계약이 그 종류 하나뿐인지
package manifest

// Only reports whether kind is the one contract the project declares.
func (e *Effective) Only(kind string) bool {
	return !e.Mixed() && e.Has(kind)
}
