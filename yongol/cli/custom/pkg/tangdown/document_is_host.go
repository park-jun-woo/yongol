//ff:func feature=tangdown type=util control=selection
//ff:what Document.isHost — do 문장이 패키지 경로 path의 함수(name, 빈 값이면 아무 함수)를 부르는지
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// isHost reports whether the do statement e of d calls a function of the
// package at See path path (through its tangdown:참조 alias) named name, or
// any function of it when name is empty.
func (d *Document) isHost(e ast.Exec, path, name string) bool {
	switch {
	case e.Func == nil:
		return false
	default:
		p, _ := d.seePath(e.Func.Alias)
		return p == path && (name == "" || e.Func.Name == name)
	}
}
