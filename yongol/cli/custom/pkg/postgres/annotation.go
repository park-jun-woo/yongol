//ff:type feature=postgres type=model
//ff:what annotation — 주석 안의 yongol 표시 하나(@tag key=value …)
package postgres

// annotation is one `@tag key=value ...` marker read from a comment.
type annotation struct {
	tag    string            // lower case, without "@"
	args   map[string]string // key (lower case) → value as written
	offset int               // byte offset of the "@"
}
