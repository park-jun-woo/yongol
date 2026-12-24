//ff:type feature=manifest type=model
//ff:what node — 그래프 노드 Spec(종류와 이름: rule/cond/waiver/invariant)
package manifest

// node is the tangine Spec of every node of the manifest graph. Kind is the
// node role (SpecName); Name is the rule ID, condition, or invariant.
type node struct {
	Kind  string
	Name  string
	Level string `json:",omitempty"` // invariant nodes: check | lint
}
