//ff:func feature=generate type=test control=sequence
//ff:what txOffOps 시험 — transaction: false인 op만, 목록 없으면 빈 집합
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/features"
)

func TestTxOffOps(t *testing.T) {
	if got := txOffOps(nil); len(got) != 0 {
		t.Errorf("nil catalog: %v", got)
	}
	off, on := false, true
	f := &features.Document{Features: []features.Feature{{Ops: []features.Op{
		{OperationID: "Login", Transaction: &off},
		{OperationID: "Signup"},
		{OperationID: "Odd", Transaction: &on},
	}, Topics: []features.Topic{{Handle: "OnOff", Transaction: &off}, {Handle: "OnAuto"}}}}}
	if got := txOffOps(f); !reflect.DeepEqual(got, map[string]bool{"Login": true, "OnOff": true}) {
		t.Errorf("got %v", got)
	}
}
