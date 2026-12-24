//ff:type feature=manifest type=model
//ff:what FrontendAuth — 프런트엔드가 토큰을 받는 필드·갱신·저장소·역할 필드
package manifest

// FrontendAuth is frontend.auth.
type FrontendAuth struct {
	TokenField   string `yaml:"token_field"`
	RefreshField string `yaml:"refresh_field"`
	RefreshOp    string `yaml:"refresh_op"`
	Store        string `yaml:"store"`      // localStorage | memory
	RoleField    string `yaml:"role_field"` // auth.claims field the menu role filter reads
}
