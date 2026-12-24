//ff:func feature=stoa type=test control=sequence
//ff:what opLabel — "ID (METHOD route)"
package stoa

import "testing"

func TestOpLabel(t *testing.T) {
	if got := opLabel(operation{ID: "CreatePost", Method: "POST", Route: "/posts"}); got != "CreatePost (POST /posts)" {
		t.Fatal(got)
	}
}
