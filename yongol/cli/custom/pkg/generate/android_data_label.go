//ff:func feature=generate type=util control=sequence
//ff:what androidData.Label — 앱 이름을 strings.xml의 값으로(Android 자원 표기와 XML을 차례로 막는다)
package generate

import (
	"bytes"
	"encoding/xml"
	"strings"
)

// Label is the app name as the text of a string resource: Android reads
// quotes, backslashes and a leading '@' or '?' as its own notation.
func (d androidData) Label() (string, error) {
	s := strings.NewReplacer(`\`, `\\`, `"`, `\"`, `'`, `\'`).Replace(d.Name)
	if strings.HasPrefix(s, "@") || strings.HasPrefix(s, "?") {
		s = `\` + s
	}
	var b bytes.Buffer
	err := xml.EscapeText(&b, []byte(s))
	return b.String(), err
}
