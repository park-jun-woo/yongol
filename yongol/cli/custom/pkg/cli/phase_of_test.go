//ff:func feature=cli type=test control=sequence
//ff:what phaseOf — V는 validate(교차 코드는 다섯째 글자), P와 짧은 코드는 parse
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPhaseOf(t *testing.T) {
	if phaseOf("MOV-001") != diagnostic.PhaseValidate || phaseOf("TGV") != diagnostic.PhaseValidate || phaseOf("PGP-001") != diagnostic.PhaseParse || phaseOf("") != diagnostic.PhaseParse || phaseOf("FTOAV-001") != diagnostic.PhaseValidate || phaseOf("OAPGP-001") != diagnostic.PhaseParse || phaseOf("V-001") != diagnostic.PhaseParse {
		t.Error("wrong phase")
	}
}
