//ff:func feature=oatg type=test-helper control=sequence
//ff:what testBound — testAPI에 묶은 op 문서 하나(testDoc)의 do 문
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// testBound returns the do statements of the operation document of op
// running steps (testDoc), bound to the operations of testAPI.
func testBound(t *testing.T, op string, steps ...string) []boundExec {
	t.Helper()
	set := &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, "services/post/"+op+".md", testDoc(op, steps...))}}
	return boundExecs(set, opIndex(testOps(t)))
}
