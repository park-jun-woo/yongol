//ff:func feature=oatg type=test control=sequence
//ff:what typedFormat — date-time·date·uuid만 참
package oatg

import "testing"

func TestTypedFormat(t *testing.T) {
	if !typedFormat("date-time") || !typedFormat("date") || !typedFormat("uuid") || typedFormat("email") || typedFormat("") {
		t.Error("typedFormat")
	}
}
