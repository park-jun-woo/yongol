//ff:type feature=hurl type=model
//ff:what MultipartParam — [Multipart] 항목 하나(값 또는 file,이름; 내용형식)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// MultipartParam is one [MultipartFormData] line: either "name: value"
// (Value set) or "name: file,path; content/type" (File set, ContentType
// possibly empty). Pos is the start of the name.
type MultipartParam struct {
	diagnostic.Pos
	Name        Template
	Value       *Template
	File        *Template
	ContentType string
}
