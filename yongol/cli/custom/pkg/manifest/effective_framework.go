//ff:func feature=manifest type=util control=selection
//ff:what Effective.framework — 선언한 계약에 대응하는 Go 프레임워크. 복합이면 적지 않으므로 빈 값
package manifest

// framework is the backend.framework the declared contracts call for. With
// several contracts no single one fits, so the key stays unwritten ("").
func (e *Effective) framework() string {
	switch {
	case e.Mixed():
		return ""
	case e.Has(ControllerOpenCLI):
		return "cobra"
	default:
		return DefaultFramework
	}
}
