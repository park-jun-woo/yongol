//ff:func feature=cli type=test control=iteration dimension=1
//ff:what TestCheckMFA — 다 이은 2단계 로그인 명세는 깨끗하고, 한 곳씩 깨뜨리면 그 코드만 나며, 2단계를 끄면 켰을 때의 검사는 돌지 않는다
package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/yongol"
)

func TestCheckMFA(t *testing.T) {
	const (
		api      = "shop/api/openapi.yaml"
		pending  = "      operationId: VerifyMFA\n      x-yongol-token-type: mfa_pending\n"
		open     = pending + "      security: []\n"
		verify   = "shop/services/auth/VerifyMFA.md"
		refresh  = "`인증`.`RefreshToken`"
		on       = "    mfa: {"
		off      = "    mfa: {enabled: false, "
		services = "shop/services/auth/"
	)
	for _, tc := range []struct {
		name  string
		edits []string // file, from, to; repeated
		want  string   // the codes, each once
	}{
		{"complete", nil, ""},
		{"open second step", []string{api, pending, open}, "OAV-009 FTOAV-003"},
		{"unknown token type", []string{api, pending, strings.Replace(pending, "mfa_pending", "mfa", 1)}, "OAV-009"},
		{"nobody calls Next", []string{services + "Login.md", "`mfa`.`Next`", "`mfa`.`Start`"}, "TGMFV-005 YGV-034"},
		{"no MfaRemove", []string{"dbs/main/models/auth/mfa.sql", "name: MfaRemove", "name: MfaGone"}, "TGMOV-012"},
		{"MfaEnabled gives a time", []string{"dbs/main/models/auth/mfa.sql", "SELECT EXISTS (SELECT 1 FROM user_mfa WHERE user_id = @user_id AND confirmed_at IS NOT NULL) AS enabled", "SELECT confirmed_at FROM user_mfa WHERE user_id = @user_id"}, "TGMOV-012"},
		{"MfaEnabled gives a row", []string{"dbs/main/models/auth/mfa.sql", "SELECT EXISTS (SELECT 1 FROM user_mfa WHERE user_id = @user_id AND confirmed_at IS NOT NULL) AS enabled", "SELECT user_id, confirmed_at FROM user_mfa WHERE user_id = @user_id"}, "TGMOV-012"},
		{"refresh although issue_refresh is false", []string{"manifest.yaml", "issue_refresh: true", "issue_refresh: false"}, "TGMFV-006"},
		{"undeclared claim", []string{verify, `role: 맥락["users"]["role"]`, `rank: 맥락["users"]["role"]`}, "TGMFV-003"},
		{"reserved amr", []string{"manifest.yaml", `Role: "role:string"`, `Role: "role:string", Amr: "amr:string"`}, "MFV-014"},
		{"off, still referenced", []string{"manifest.yaml", on, off}, "YGV-034"},
		{"off, the checks of on", []string{"manifest.yaml", on, off, api, pending, open, "manifest.yaml", `Role: "role:string"`, `Role: "role:string", Amr: "amr:string"`}, "YGV-034 FTOAV-003 PGMFV-002"},
	} {
		specs := filepath.Join(t.TempDir(), "yongol")
		if err := os.CopyFS(specs, os.DirFS(filepath.Join("..", "generate", "testdata", "mfa"))); err != nil {
			t.Fatal(err)
		}
		for i := 0; i+2 < len(tc.edits); i += 3 {
			replaceIn(t, filepath.Join(specs, tc.edits[i]), tc.edits[i+1], tc.edits[i+2])
		}
		diags := checkAll(yongol.ParseAll(specs), "")
		got, want := strings.Fields(codesText(diags)), strings.Fields(tc.want)
		slices.Sort(got)
		slices.Sort(want)
		if got = slices.Compact(got); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v: %v", tc.name, got, want, diags)
		}
	}
}
