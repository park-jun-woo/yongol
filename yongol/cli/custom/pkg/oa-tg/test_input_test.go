//ff:func feature=oatg type=test-helper control=sequence
//ff:what testInput — testAPI와 op 문서 하나(testDoc)로 규칙 입력을 만든다
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/openapi"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// testInput builds the rule input of testAPI and the operation document
// services/post/<op>.md running steps (testDoc).
func testInput(t *testing.T, op string, steps ...string) *input {
	t.Helper()
	set := &tangdown.Set{Docs: []*tangdown.Document{parseDoc(t, "services/post/"+op+".md", testDoc(op, steps...))}}
	return newInput(set, map[string]*openapi.Document{"shop": parseAPI(t, testAPI)})
}
