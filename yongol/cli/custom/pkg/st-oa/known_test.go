//ff:func feature=stoa type=test control=sequence
//ff:what known — 풀린 스키마는 found, nil은 unknown
package stoa

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestKnown(t *testing.T) {
	if known(openapi3.NewStringSchema()) != found || known(nil) != unknown {
		t.Fatal("known")
	}
}
