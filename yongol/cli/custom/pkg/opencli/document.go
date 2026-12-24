//ff:type feature=opencli type=model
//ff:what Document — 공식 스키마로 검증된 CLI 선언과 명령 경로 목록
package opencli

import "github.com/bcdxn/opencli/spec"

type Document struct {
	Path     string
	Info     spec.Info
	Global   *spec.Global
	Commands []Command // root first, then children in path order
}
