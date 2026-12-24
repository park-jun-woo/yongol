//ff:func feature=manifest type=test control=sequence
//ff:what Resolve — mfa 블록이 있고 enabled가 없으면 켜짐, false면 꺼짐, 꺼지면 Tokens에 mfa 토큰 없음
package manifest

import "testing"

func TestResolveMFA(t *testing.T) {
	of := func(m *MFA) *Effective { return Resolve(&Manifest{Backend: Backend{Auth: &Auth{Type: "jwt", MFA: m}}}) }
	if e := of(nil); e.MFA || len(e.Tokens) != 2 {
		t.Errorf("no mfa block: off, 2 tokens: %+v", e)
	}
	if e := of(&MFA{}); !e.MFA || len(e.Tokens) != 4 || e.Tokens[2].Kind != TokenMFAPending || e.Tokens[3].Kind != TokenMFASetup {
		t.Errorf("mfa block without enabled: on, 4 tokens: %+v", e)
	}
	if e := of(&MFA{Enabled: ptrBool(true)}); !e.MFA {
		t.Error("enabled true: on")
	}
	e := of(&MFA{Enabled: ptrBool(false)})
	if e.MFA || len(e.Tokens) != 2 || e.Tokens[0].Kind != TokenAccess || e.Tokens[1].Kind != TokenRefresh {
		t.Errorf("enabled false: off, no mfa_pending/mfa_setup: %+v", e.Tokens)
	}
}
