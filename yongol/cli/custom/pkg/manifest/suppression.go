//ff:type feature=manifest type=model
//ff:what Suppression — 발견은 있었으나 그래프에서 꺾이거나 가려진 반박
package manifest

// Suppression records a rebuttal whose detector found violations but which
// did not become a diagnostic: an exception defeated it, a waiver did, or a
// superseding rule excluded it (chain suppression).
type Suppression struct {
	Rule RuleID
	By   []string // what defeated it: "except X-PROXY", "waiver: <reason>", "superseded"
}
