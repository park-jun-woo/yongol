//ff:func feature=manifest type=util control=sequence
//ff:what frontendOff — 프런트엔드가 꺼졌는지의 유일한 판정: frontend.enabled: false로 적혔을 때만(순수 백엔드, Style·STML 없음)
package manifest

// frontendOff is the one judgment of "the frontend is off": true only
// when frontend.enabled is written as false, a backend-only project with
// no Style and no STML. Empty lang/framework never turn it off, and an
// unwritten enabled is not off either (MFV-058 reports it). Resolve
// also disables the frontend of a project with OpenCLI or without OpenAPI before downstream checks. With it
// off, no app's style.css or frontend/ is read.
func frontendOff(f *Frontend) bool {
	return f != nil && f.Enabled != nil && !*f.Enabled
}
