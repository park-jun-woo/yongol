package manifest

// Node kinds (node.Kind).
const (
	kindRule      = "rule"
	kindCond      = "cond"
	kindWaiver    = "waiver"
	kindInvariant = "invariant"
)

// factsKey is the single tangine context key: it holds the typed *Facts.
const factsKey = "facts"
