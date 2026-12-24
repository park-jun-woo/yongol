//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:type feature=tangdown type=model
//ff:what boundExec — 바인딩이 필요한 do/undo 간선 하나(함수 키 "별칭.함수", 줄)
package tangdown

// boundExec is a do/undo edge that takes a binding, keyed "alias.Func".
type boundExec struct {
	Key  string
	Line int
}
