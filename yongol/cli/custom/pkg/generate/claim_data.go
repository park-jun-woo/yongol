//ff:type feature=generate type=model
//ff:what claimData — manifest claim 하나의 JWT 키와 맥락 current-claim 키(kebab)
package generate

// claimData is one manifest backend.auth.claims entry: the JWT claim key
// and its kebab-case key in 맥락["current-claim"].
type claimData struct {
	Key   string
	Kebab string
}
