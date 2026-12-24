//ff:func feature=schema type=util control=sequence
//ff:what Diagnostic.String — "file:line:col: CODE: message" 형태로 쓴다
package schema

import "fmt"

// String renders the diagnostic as "file:line:col: CODE: message".
func (d Diagnostic) String() string {
	return fmt.Sprintf("%s:%d:%d: %s: %s", d.File, d.Line, d.Col, d.Code, d.Message)
}
