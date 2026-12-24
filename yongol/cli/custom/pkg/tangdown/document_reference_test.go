//ff:func feature=tangdown type=test control=sequence
//ff:what Document.reference — 경로·자리·주인·위치로 Reference를 만드는지 본다
package tangdown

import (
	"reflect"
	"testing"

	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestDocumentReference(t *testing.T) {
	d := &Document{Path: "services/things.md", Kind: KindResource, Source: []byte("a\n\t- b\n"), AST: &ast.Document{Subject: "things"}}
	got := d.reference([]string{"me", "id"}, "rule", "주인", ast.Span{Line: 2})
	want := Reference{Doc: "things", Kind: KindResource, Steps: []string{"me", "id"}, Site: "rule", Owner: "주인",
		Pos: diagnostic.Pos{File: "services/things.md", Line: 2, Col: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
