//ff:func feature=openapi type=test control=sequence
//ff:what supportedVersions — ruleSets의 키를 정렬해 준다(지금은 3.1.0 하나)
package openapi

import (
	"slices"
	"testing"
)

func TestSupportedVersions(t *testing.T) {
	if got := supportedVersions(); !slices.Equal(got, []string{"3.1.0"}) {
		t.Errorf("got %v", got)
	}
}
