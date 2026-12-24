//ff:type feature=openapi type=model
//ff:what Pos — OpenAPI 파일 안의 위치(파일, 1부터 세는 줄·열)
package openapi

// Pos is a location in an OpenAPI file. Line and Col are 1-based; Col
// counts bytes from the start of the line, as yaml does. 0 means unknown.
// It has the shape of schema.Pos, manifest.Pos and hurl.Pos so the SSOT
// diagnostics can be mapped onto one shared type later.
type Pos struct {
	File string
	Line int
	Col  int
}
