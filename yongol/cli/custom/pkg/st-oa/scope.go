//ff:type feature=stoa type=model
//ff:what scope — ctx 하나의 범위: 페이지 하나(또는 레이아웃 하나)의 요소 전부와 그 사이트의 app·계약
package stoa

import "github.com/park-jun-woo/stml"

// scope is the ctx of one page or one layout: its elements write and read
// the same keys. Contracts are the component contracts of its site.
type scope struct {
	App       string
	Elements  []*stml.Element
	Contracts map[string]*stml.Contract
}
