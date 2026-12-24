//ff:type feature=stoa type=model
//ff:what contractUse — app 하나의 컴포넌트 계약 하나(components/<name>.yaml)
package stoa

import "github.com/park-jun-woo/stml"

// contractUse is one component contract of the site of App.
type contractUse struct {
	App      string
	Contract *stml.Contract
}
