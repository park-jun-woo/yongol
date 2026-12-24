//ff:type feature=oatg type=model
//ff:what use — 문서 하나가 읽는 request·query 읽기(묶인 op, 문서 종류·폴더, 읽는 자리, 둘째 단계: 빈 값이면 루트 통째)
package oatg

import "github.com/park-jun-woo/yongol/pkg/tangdown"

// use is one read of the request or query root by any TANGDOWN document: the
// operation the document is bound to (nil when it names none), the
// document's kind and folder, the site of the read (tangdown.Reference Site:
// rule, ground, requires or argument) and the second step, "" when the
// whole root is read.
type use struct {
	Op   *operation
	Kind tangdown.Kind
	Dir  string
	Site string
	Name string
}
