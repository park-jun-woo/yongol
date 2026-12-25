//ff:type feature=cli type=model
//ff:what auditFile — 감사 자료에 싣는 파일 하나의 상대 경로와 SHA-256
package cli

type auditFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}
