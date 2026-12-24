//ff:type feature=huoa type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(Hurl 파일 경로, 경로를 맞춘 Hurl 요청, OpenAPI operation, smoke.hurl 유무)
package huoa

// input is what the rules read: the requests of every .hurl file sent to
// {{host}}, in file and source order, each matched to its operation; the
// operations of the app's OpenAPI document in app, route and method
// order; the path of every .hurl file; and whether a smoke.hurl is among
// the files. Keys says that the project issues API keys.
type input struct {
	Paths      []string
	Calls      []call
	Operations []operation
	Smoke      bool
	Keys       bool
}
