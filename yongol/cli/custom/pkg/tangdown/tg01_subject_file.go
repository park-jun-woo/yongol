//ff:func feature=tangdown type=rule control=sequence
//ff:what YGV-001 — 주제가 파일 이름(확장자 뺀)과 다르다
package tangdown

import (
	"fmt"
	"path/filepath"
	"strings"
)

// tg01SubjectFile finds a subject that differs from the file name: the
// file name is the table key or operation name other SSOTs look up.
func tg01SubjectFile(d *Document) []finding {
	base := strings.TrimSuffix(filepath.Base(d.Path), filepath.Ext(d.Path))
	if d.AST.Subject == base {
		return nil
	}
	return []finding{{At: d.AST.SubjectNameSpan, Message: fmt.Sprintf("subject %q differs from the file name %q", d.AST.Subject, base), Advice: "Name the file after the subject, or change the subject"}}
}
