//ff:type feature=cli type=model
//ff:what auditReport — yongol-audit/v1 JSON의 고정 구조. 확정하지 못한 항목은 생략하지 않고 null로 쓴다
package cli

// auditReport is the yongol-audit/v1 document. No field is omitted: null
// means undetermined, which is not the same as an empty list.
type auditReport struct {
	Format    string          `json:"format"`
	Service   string          `json:"service"`
	Version   string          `json:"version"`
	Files     []auditFile     `json:"files"`
	Database  []auditDatabase `json:"database"`
	UserInput []auditInput    `json:"user_input"`

	// The specs do not determine these yet, so they are always null.
	Egress      any `json:"egress"`
	Writable    any `json:"writable"`
	Processes   any `json:"processes"`
	Security    any `json:"security"`
	ImageDigest any `json:"image_digest"`
	AdminRoles  any `json:"admin_roles"`
}
