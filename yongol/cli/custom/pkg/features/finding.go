//ff:type feature=features type=model
//ff:what finding — 탐지 함수가 찾은 위반 하나(키 경로, 메시지, 조언)
package features

// finding is one violation found by a detector: the key path it concerns
// (positioned through Source.At), what is wrong and how to fix it.
type finding struct {
	Path    string
	Message string
	Advice  string
}
