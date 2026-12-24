//ff:func feature=tangdown type=util control=sequence
//ff:what Document.responseReads — tangstd response do가 인자로 읽는 맥락 루트 키(응답 do가 아니면 없음)
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// responseReads returns the context root keys a do of tangstd's response
// package (JSON, NoContent, Redirect, File …) reads in its arguments, and
// nil for any other statement.
func (d *Document) responseReads(e ast.Exec) []string {
	if e.Func == nil {
		return nil
	}
	if p, _ := d.seePath(e.Func.Alias); p != pathResponse {
		return nil
	}
	return argCtxRoots(e.Args)
}
