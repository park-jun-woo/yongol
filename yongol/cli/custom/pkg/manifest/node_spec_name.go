//ff:func feature=manifest type=rule control=sequence
//ff:what node.SpecName — Spec 이름은 노드 종류
package manifest

// SpecName returns the node kind.
func (n node) SpecName() string { return n.Kind }
