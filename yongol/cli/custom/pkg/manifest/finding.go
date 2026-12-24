//ff:type feature=manifest type=model
//ff:what Finding — 탐지 함수가 찾은 위반 하나(키 경로와 메시지)
package manifest

// Finding is one violation found by a detector: the key path it concerns
// (positioned through manifest.Source.At) and a message.
type Finding struct {
	Path    string
	Message string
}
