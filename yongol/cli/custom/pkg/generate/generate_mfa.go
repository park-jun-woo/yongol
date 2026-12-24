//ff:func feature=generate type=generator control=sequence
//ff:what generateMFA — 2단계 인증이 켜졌으면 TANGDOWN이 yongol/mfa로 부르는 internal/mfa를 쓴다(데이터베이스가 있어야 한다)
package generate

import (
	"errors"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// generateMFA writes internal/mfa, the package TANGDOWN references as
// yongol/mfa, when two-factor login is on (eff.MFA). It keeps the secrets
// through the model queries, so a project without a database (db) is an
// error.
func generateMFA(backend, module string, m *manifest.Manifest, eff *manifest.Effective, db bool) error {
	if !eff.MFA {
		return nil
	}
	if !db {
		return errors.New("backend.auth.mfa: two-factor login needs a database for its secrets (specs/dbs/<name> with the Mfa queries)")
	}
	auth := authFor(m, nil, module)
	return renderTemplate("mfa.go.tmpl", filepath.Join(backend, "internal", "mfa", "mfa.go"), auth.MFA)
}
