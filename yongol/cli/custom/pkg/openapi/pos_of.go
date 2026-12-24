//ff:func feature=openapi type=util control=sequence
//ff:what PosOf — kin-openapi Location을 diagnostic.Pos로(nil이면 빈 Pos, 파일 이름의 URL 이스케이프는 푼다, 열은 글자 단위 그대로)
package openapi

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// PosOf converts a kin-openapi origin location into a Pos. A nil location
// (origin not recorded) gives the zero Pos. kin-openapi records the file
// as a URL string ("a%20b.yaml"); PosOf turns it back into the file path.
//
// Col is the location's own column, which kin-openapi takes from yaml.v3
// and counts in characters, not in the bytes diagnostic.Pos documents:
// PosOf has no source to convert it with, so on a line with multibyte
// characters before the element it is smaller than the byte column. The
// diagnostics of Parse are converted (diagnostic.ByteCol over the file
// each one is in); a caller placing its own diagnostic from an origin
// converts the same way with the file's bytes.
func PosOf(l *openapi3.Location) diagnostic.Pos {
	if l == nil {
		return diagnostic.Pos{}
	}
	return diagnostic.Pos{File: originFile(l.File), Line: l.Line, Col: l.Column}
}
