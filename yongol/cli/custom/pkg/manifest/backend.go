//ff:type feature=manifest type=model
//ff:what Backend — 백엔드 대상·TANGDOWN 표면 언어·인증·HTTP·보안·관측 결정
package manifest

// Backend is the backend: target stack, the TANGDOWN surface language, auth,
// abuse limits and the HTTP-level policies of the generated server. The
// databases are not declared here: each is a folder specs/dbs/<name>/.
type Backend struct {
	Controller      string                `yaml:"controller" list:"ControllerList"` // the one contract kind; "" when written as a list
	ControllerList  []string              `yaml:"-"`                                // backend.controller written as a list; nil when it is not
	Lang            string                `yaml:"lang"`
	Framework       string                `yaml:"framework"`
	Module          string                `yaml:"module"`
	Tangdown        string                `yaml:"tangdown"` // surface language of the TANGDOWN documents (services/**/*.md): ko or en, required
	Middleware      []string              `yaml:"middleware"`
	Auth            *Auth                 `yaml:"auth"`
	RateLimit       map[string]*RateLimit `yaml:"rate_limit"` // key = OpenAPI operationId
	CORS            *CORS                 `yaml:"cors"`
	HTTP            *HTTP                 `yaml:"http"`
	WS              *WS                   `yaml:"ws"`
	Observability   *Observability        `yaml:"observability"`
	SecurityHeaders *SecurityHeaders      `yaml:"security_headers"`
	Error           *ErrorEnvelope        `yaml:"error"`
}
