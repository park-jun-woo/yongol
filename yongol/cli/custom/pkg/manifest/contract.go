//ff:type feature=manifest type=model
//ff:what contract — 계약 종류 하나: backend.controller에 적는 이름과 app 폴더 안 고정 파일
package manifest

// contract is one kind of interface contract: the name backend.controller
// selects it by and the fixed place of its document inside an app folder.
type contract struct {
	Kind string
	File string
}
