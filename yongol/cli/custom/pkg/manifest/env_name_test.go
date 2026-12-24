//ff:func feature=manifest type=test control=sequence
//ff:what envName — 환경 변수 이름 꼴만 참
package manifest

import "testing"

func TestEnvName(t *testing.T) {
	if !envName("JWT_SECRET") || !envName("_x1") {
		t.Error("JWT_SECRET and _x1 are env names")
	}
	if envName("1X") || envName("A-B") || envName("") {
		t.Error("1X, A-B and empty are not env names")
	}
	for _, name := range []string{"", "SECRET", "1", "_x1", "한글", "A-B", "A\n"} {
		in := &input{m: &Manifest{Backend: Backend{Auth: &Auth{SecretEnv: name, MFA: &MFA{EncryptKeyEnv: name}}}}}
		if got := len(mm01EncryptKeyEnv(in)) == 0; got != envName(name) {
			t.Errorf("MFV-028 changed for %q", name)
		}
		if got := len(ma04SecretEnvName(in)) == 0; got != (name == "" || envName(name)) {
			t.Errorf("MFV-009 changed for %q", name)
		}
	}
}
