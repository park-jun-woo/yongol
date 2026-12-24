//ff:type feature=stoa type=model
//ff:what input — 규칙이 읽는 것: app별 OpenAPI op·문서, op를 부르는 요소(fetch·action·logout), 컴포넌트 요소, 컴포넌트 계약
package stoa

import "github.com/park-jun-woo/yongol/pkg/openapi"

// input is what the rules read, gathered once by newInput from every
// app that has both an STML site and a loaded OpenAPI document.
type input struct {
	Ops       map[opKey]operation          // (app, operationId) -> operation
	Docs      map[string]*openapi.Document // app -> its OpenAPI document ($ref of contracts)
	Calls     []use                        // data-fetch, data-action and data-logout, in site order
	Comps     []use                        // data-component elements, in site order
	Contracts []contractUse                // component contracts, apps and names in order
}
