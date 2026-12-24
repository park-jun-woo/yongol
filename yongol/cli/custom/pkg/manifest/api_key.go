//ff:type feature=manifest type=model
//ff:what APIKey — 발급한 API 키의 접두어와 해시를 두는 테이블
package manifest

// APIKey is backend.auth.api_key. Its presence opens the operations whose
// contract declares an API key scheme to issued keys. A key is Prefix and
// random characters; Table holds its SHA-256 hash, never the key.
type APIKey struct {
	Prefix string `yaml:"prefix"`
	Table  string `yaml:"table"` // DDL table, named like user_table
}
