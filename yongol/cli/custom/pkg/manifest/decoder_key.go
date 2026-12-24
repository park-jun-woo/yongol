//ff:func feature=manifest type=parser control=sequence
//ff:what decoder.key — 맵 키 하나를 받아도 되는지(문자열 스칼라, 병합 키 아님, 처음 나옴). 받으면 키가 적힌 자리를 위치로 적는다
package manifest

import (
	"fmt"

	"github.com/tangine/tangine/go/pkg/tangine"
	"github.com/tangine/tangstd/go/pkg/expression"
	"gopkg.in/yaml.v3"
)

// key accepts one mapping key: a string scalar (an alias to one is
// followed) that is not a merge key and has not been seen in this mapping.
// A number, boolean or null key is not silently turned into a string.
// Diagnostics and the recorded position are those of the key as written
// (at), not of the anchor an alias points to. On acceptance it returns true.
func (d *decoder) key(at *yaml.Node, path string, seen map[string]*yaml.Node) bool {
	k := unalias(at)
	if k.Tag == "!!merge" {
		d.report(at, CodeMergeKey, "merge key \"<<\" is not supported in "+describe(path)+"; write the keys out")
		return false
	}
	if k.Kind != yaml.ScalarNode || k.Tag != "!!str" {
		d.report(at, CodeType, "keys in "+describe(path)+" must be strings, got "+kindAt(k, path))
		return false
	}
	duplicate, _ := expression.HasKey(nil, tangine.Backing{
		tangine.InSpec{Name: "value", Value: seen},
		tangine.InSpec{Name: "key", Value: k.Value},
	})
	if duplicate > 0 {
		first := seen[k.Value]
		d.report(at, CodeDuplicate, fmt.Sprintf("duplicate key %q in %s (first at line %d)", k.Value, describe(path), first.Line))
		return false
	}
	seen[k.Value] = at
	d.src.Positions[join(path, k.Value)] = d.pos(at)
	return true
}
