//ff:type feature=postgres type=model
//ff:what queryFile — 쿼리 파일 하나의 변환 문맥(원문 토큰, sqlc 표기, embed 사용 여부, 읽은 name 주석)
package postgres

// queryFile is the conversion context of one sqlc query file: the shared
// source context, the sqlc references found in its tokens, which
// sqlc.embed calls (by start offset) a result column has taken, and which
// name-comment tokens (by index) a statement has read.
type queryFile struct {
	*sourceFile
	refs    []sqlcRef
	embeds  map[int]bool
	headers map[int]bool
}
