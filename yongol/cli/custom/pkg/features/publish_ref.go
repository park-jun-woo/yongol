//ff:type feature=features type=model
//ff:what publishRef — 검사용으로 펼친 op 발행 하나(키 경로와 발행하는 op)
package features

// publishRef is one publish of an op flattened out: its key path
// ("features[0].ops[2].publish[0]"), the publish and the op's name.
type publishRef struct {
	Path    string
	Publish Publish
	Op      string
}
