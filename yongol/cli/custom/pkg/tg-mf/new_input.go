//ff:func feature=tgmf type=util control=iteration dimension=1
//ff:what newInput — 파싱된 TANGDOWN 문서, manifest 인증·클레임, 루트 역할과 예약 역할, 선언한 내장 백엔드 블록을 규칙 입력에 펼친다
package tgmf

import (
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// newInput keeps the documents of s that parsed, backend.auth.claims of m
// (Auth false when m has no backend.auth), the known roles (the ids of
// the root roles and the reserved roles) and which of the built-in
// backend blocks session:, cache: and file: m declares.
func newInput(s *tangdown.Set, m *manifest.Manifest, keyOps map[string]bool) *input {
	in := &input{KeyOps: keyOps, Roles: map[string]bool{}, Backends: map[string]bool{"session": m.Session != nil, "cache": m.Cache != nil, "file": m.File != nil}}
	for _, d := range s.Docs {
		if d.AST != nil {
			in.Docs = append(in.Docs, d)
		}
	}
	if a := m.Backend.Auth; a != nil {
		in.Auth, in.Claims = true, a.Claims
	}
	if in.MFA = manifest.Resolve(m).MFA; in.MFA {
		in.IssueRefresh = m.Backend.Auth.MFA.IssueRefresh
	}
	for _, r := range reservedRoles {
		in.Roles[r] = true
	}
	for _, r := range m.Roles {
		in.Roles[r.ID] = true
	}
	return in
}
