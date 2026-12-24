//ff:func feature=generate type=util control=iteration dimension=1
//ff:what mfaFor — 2단계 인증이 켜졌으면 그 값(기본값 적용, 0이나 빈 값은 무제한이 아니라 기본값), 아니면 nil
package generate

import (
	"cmp"
	"slices"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/park-jun-woo/yongol/pkg/manifest"
)

// mfaFor returns the values of two-factor login, nil when it is off (e is
// the resolved manifest of auth a). An empty issuer is the project title;
// a lockout, count or lifetime that is not declared takes the GRAMMAR
// default. The reserved role signed is everyone. The durations parse: yongl manifest check has read them.
func mfaFor(e *manifest.Effective, a *manifest.Auth, docs []*openapi3.T, module string, claims []claimData) *mfaData {
	if !e.MFA {
		return nil
	}
	m := a.MFA
	d := &mfaData{
		Module: module, Issuer: cmp.Or(m.Issuer, e.Title), KeyEnvs: []string{m.EncryptKeyEnv},
		MaxAttempts: cmp.Or(m.MaxAttempts, manifest.DefaultMFAMaxAttempts), BackupCodes: cmp.Or(m.BackupCodes, manifest.DefaultMFABackupCodes),
		UserClaim: e.MFAClaims.UserID, RoleClaim: e.MFAClaims.Role, RoleKebab: kebabName(e.MFAClaims.Role), AccountClaim: e.MFAClaims.Account,
		Claims: claims, TokenTypes: tokenTypes(docs),
	}
	if m.EncryptKeyPreviousEnv != "" {
		d.KeyEnvs = append(d.KeyEnvs, m.EncryptKeyPreviousEnv)
	}
	seconds := func(s, def string) int64 {
		v, _ := time.ParseDuration(cmp.Or(s, def))
		return int64(max(v, time.Second) / time.Second)
	}
	d.PendingSeconds = seconds(m.PendingTTL, manifest.DefaultMFAPendingTTL)
	d.SetupSeconds = seconds(m.SetupTTL, manifest.DefaultMFASetupTTL)
	d.LockoutSeconds = seconds(m.Lockout, manifest.DefaultMFALockout)
	d.Everyone = slices.Contains(m.RequiredRoles, "signed")
	for _, role := range m.RequiredRoles {
		if role != "signed" {
			d.Roles = append(d.Roles, role)
		}
	}
	return d
}
