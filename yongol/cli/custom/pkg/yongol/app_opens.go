//ff:func feature=orchestrator type=accessor control=sequence
//ff:what App.Opens — app이 그 문을 여는지: 선언된 계약의 파일이 app 폴더에 있다
package yongol

import "github.com/park-jun-woo/yongol/pkg/features"

// doorContracts is the contract behind each door.
var doorContracts = map[features.Door]SSOTKind{
	features.DoorHTTP: KindOpenAPI,
	features.DoorCLI:  KindOpenCLI,
	features.DoorWS:   KindAsyncAPI,
}

// Opens reports whether a has the contract of door: backend.controller
// declares its kind and the app folder holds the file, parsed or not.
func (a *App) Opens(door features.Door) bool {
	p, ok := a.Presences[doorContracts[door]]
	return ok && p != SSOTAbsent
}
