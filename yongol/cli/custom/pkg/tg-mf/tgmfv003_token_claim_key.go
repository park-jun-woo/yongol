//ff:func feature=tgmf type=rule control=iteration dimension=1
//ff:what TGMFV-003 — auth.IssueToken·RefreshToken의 claims 객체 키가 선언한 클레임 키가 아님(위치: 그 키)
package tgmf

// tgmfv003TokenClaimKey finds keys of the claims object written to
// IssueToken or RefreshToken of tangstd/auth, or given to yongol/mfa, that are no
// backend.auth.claims key (tokenClaimFindings). Nothing is judged without
// backend.auth.
func tgmfv003TokenClaimKey(in *input) []finding {
	keys := sortedKeys(claimKeys(in.Claims))
	var out []finding
	for _, d := range in.Docs {
		out = append(out, tokenClaimFindings(d, keys, in.Auth, in.MFA)...)
	}
	return out
}
