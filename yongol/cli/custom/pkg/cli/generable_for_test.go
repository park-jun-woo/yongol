//ff:func feature=cli type=test control=sequence
//ff:what generableFor — 그 접두사의 check 진단만 막는다(lint·다른 SSOT·그 SSOT가 든 교차 코드는 막지 않는다)
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestGenerableFor(t *testing.T) {
	diags := []diagnostic.Diagnostic{
		{Level: diagnostic.LevelCheck, Code: "FTP-001"},
		{Level: diagnostic.LevelLint, Code: "MFL-001"},
	}
	if generableFor(diags, "FT") || !generableFor(diags, "MF") || !generableFor(diags, "TG", "YG") {
		t.Fatal("generableFor")
	}
	cross := []diagnostic.Diagnostic{{Level: diagnostic.LevelCheck, Code: "STOAV-001"}}
	if !generableFor(cross, "ST") || !generableFor(cross, "OA") || generableFor(cross, "STOA") {
		t.Fatal("generableFor: a cross code is not a single-SSOT code")
	}
}
