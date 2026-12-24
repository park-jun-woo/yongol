//ff:type feature=schema type=model
//ff:what Pos — 원본 .sql 파일 안의 위치(파일, 1부터 세는 줄·열)
package schema

// Pos is a location in a source .sql file. Line and Col are 1-based. Col
// counts bytes from the start of the line, as go/token does.
type Pos struct {
	File string
	Line int
	Col  int
}
