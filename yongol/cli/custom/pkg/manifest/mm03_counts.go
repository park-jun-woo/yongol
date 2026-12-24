//ff:func feature=manifest type=rule control=sequence
//ff:what mm03Counts — mfa.max_attempts가 음수이거나 backup_codes가 0도 1..20도 아니면 발견
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mm03Counts reports out-of-range mfa.max_attempts and mfa.backup_codes (MFV-030).
func mm03Counts(in *input) []Finding {
	m := mmBlock(in)
	if m == nil {
		return nil
	}
	var out []Finding
	if !manifestCase(policy.CheckingMFV030, map[string]any{"count": m.MaxAttempts, "backupCodes": 0}) {
		out = append(out, Finding{Path: "backend.auth.mfa.max_attempts", Message: "mfa.max_attempts must not be negative"})
	}
	if !manifestCase(policy.CheckingMFV030, map[string]any{"count": m.BackupCodes, "backupCodes": m.BackupCodes}) {
		out = append(out, Finding{Path: "backend.auth.mfa.backup_codes", Message: "mfa.backup_codes must be 0 (default) or between 1 and 20"})
	}
	return out
}
