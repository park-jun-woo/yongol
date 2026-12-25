//ff:type feature=oatg type=model
//ff:what input — 규칙이 읽는 펼친 입력(operation, 응답 do, 거절 do, op 문서의 request·query 읽기, op 업무, 모든 문서의 request·query 읽기, 같은 app의 STML 사이트)
package oatg

import "github.com/park-jun-woo/stml"

// input is what every rule reads: the operations of the app, the
// response dos, rejection dos and request/query reads of the operation
// documents, each bound to its operation, the endpoints named after an
// operation, the request/query reads of every document, and the STML site
// of the app (nil when Check was given none).
type input struct {
	Catalogs   map[string]bool
	Operations []operation
	Answers    []answer
	Rejects    []reject
	Reads      []read
	Endpoints  []endpoint
	Uses       []use
	Site       *stml.Site
}
