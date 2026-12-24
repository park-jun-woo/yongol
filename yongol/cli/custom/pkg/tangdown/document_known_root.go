//ff:func feature=tangdown type=util control=selection
//ff:what Document.knownRoot — 루트가 문서 종류의 맥락 어휘에 드는가
package tangdown

// knownRoot reports whether root belongs to the context vocabulary of d:
// a resource document reads current-claim, request, query, client and
// table rows (kebab-case row keys of its own and parent tables; message
// is a handler-only root), and so does a cases-only document of a feature
// folder (it judges for the documents of its package); a flow document
// reads contextRoots.
func (d *Document) knownRoot(root string, flowRoots map[string]bool) bool {
	switch {
	case d.Kind == KindResource || d.casesOnly():
		return isKebab(root) && root != rootMessage
	default:
		return flowRoots[root]
	}
}
