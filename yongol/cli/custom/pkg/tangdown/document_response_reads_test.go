//ff:func feature=tangdown type=test control=sequence
//ff:what Document.responseReads — response do는 인자가 읽는 루트를, 다른 do는 nil을 돌려준다
package tangdown

import (
	"slices"
	"testing"
)

func TestDocumentResponseReads(t *testing.T) {
	d := mustDoc(t, "services/a/Op.md", KindFlow, responseFlow("",
		"  1. {post: {id: 맥락[\"posts\"][\"id\"]}, user: 맥락[\"users\"]} 로 `response`.`JSON` 한다\n"+
			"  2. {v: 맥락[\"posts\"]} 로 `외부`.`Run` 한다\n"))
	execs := d.AST.Provides[0].Execs
	if got := d.responseReads(execs[0]); !slices.Equal(got, []string{"posts", "users"}) {
		t.Errorf("response = %v", got)
	}
	if got := d.responseReads(execs[1]); got != nil {
		t.Errorf("other = %v", got)
	}
}
