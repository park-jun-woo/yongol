//ff:func feature=cli type=test control=sequence
//ff:what servicesAncestor — 가장 가까운 services 폴더, 없으면 ""(상대·절대 경로)
package cli

import "testing"

func TestServicesAncestor(t *testing.T) {
	if got := servicesAncestor("specs/services/post/A.md"); got != "specs/services" {
		t.Errorf("rel: %q", got)
	}
	if got := servicesAncestor("services/a.md"); got != "services" {
		t.Errorf("top: %q", got)
	}
	if servicesAncestor("a.md") != "" || servicesAncestor("/x/a.md") != "" {
		t.Error("found services where there is none")
	}
}
