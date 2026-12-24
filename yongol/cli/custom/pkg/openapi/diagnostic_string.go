//ff:func feature=openapi type=util control=sequence
//ff:what Diagnostic.String — "file:line:col: CODE [level]: message" 꼴로 쓴다
package openapi

import "fmt"

// String renders the diagnostic as "file:line:col: CODE [level]: message".
func (d Diagnostic) String() string {
	return fmt.Sprintf("%s:%d:%d: %s [%s]: %s", d.File, d.Line, d.Col, d.Code, d.Level, d.Message)
}
