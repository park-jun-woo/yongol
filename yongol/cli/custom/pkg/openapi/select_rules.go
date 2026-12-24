//ff:func feature=openapi type=rule control=sequence
//ff:what selectRules — 선언한 openapi 버전의 규칙 세트를 고른다. 세트가 없으면 OAP-005 진단
package openapi

import (
	"fmt"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// selectRules returns the rule set of version. A version without one
// (see ruleSets) gets a single OAP-005 diagnostic at at instead, naming
// the supported versions; the file is then neither loaded nor checked.
func selectRules(version string, at diagnostic.Pos) ([]rule, []diagnostic.Diagnostic) {
	if rules, ok := ruleSets()[version]; ok {
		return rules, nil
	}
	supported := strings.Join(supportedVersions(), ", ")
	msg := fmt.Sprintf("openapi version %q is not supported; yongol reads openapi: %s", version, supported)
	if version == "" {
		msg = "openapi version is missing; yongol reads openapi: " + supported
	}
	return nil, []diagnostic.Diagnostic{{Pos: at, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeVersion, Message: msg}}
}
