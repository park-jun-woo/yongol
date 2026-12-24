//ff:func feature=manifest type=accessor control=sequence
//ff:what Effective.Serves — 서버를 명령이 띄우는 프로젝트인지: 명령 계약과 서버 계약을 함께 선언했다(생성 패키지 internal/serve, TANGDOWN 참조 yongol/serve)
package manifest

// Serves reports whether the servers of the project are started by a
// command: it declares OpenCLI beside another contract. Then the generated
// backend has the package internal/serve, which TANGDOWN references as
// yongol/serve, instead of cmd/main.go.
func (e *Effective) Serves() bool {
	return e.Mixed() && e.Has(ControllerOpenCLI)
}
