//ff:type feature=tgmf type=model
//ff:what input — 규칙이 읽는 두 SSOT를 펼친 것(파싱된 TANGDOWN 문서, 인증 여부, 클레임, 알려진 역할, 선언한 내장 백엔드, API 키를 받는 op)
package tgmf

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// input is what the rules read: the TANGDOWN documents that parsed, whether
// the manifest declares backend.auth (Auth) and its claims by field name,
// the known roles (the root roles and the reserved roles) and the
// built-in backend blocks the manifest declares (Backends: session,
// cache, file). KeyOps are the operations that take API keys. cache, file). MFA says that two-factor login is on; IssueRefresh is then
// backend.auth.mfa.issue_refresh as declared, nil when it is not.
type input struct {
	Docs     []*tangdown.Document
	Auth     bool
	Claims   map[string]manifest.Claim
	Roles    map[string]bool
	Backends map[string]bool
	KeyOps   map[string]bool

	MFA          bool
	IssueRefresh *bool
}
