//ff:func feature=openapi type=rule control=sequence
//ff:what rules310 — openapi: 3.1.0 문서의 단독 검사 규칙 세트(스펙 검증 OAV-001, x-yongol 확장 OAV-002, 경로 매개변수 OAV-003·004, required OAV-005, 오류 응답 본문 OAV-006·007, 본문 필드 린트 OAL-001·002, 토큰 종류 OAV-009, 관측 경로 OAV-002)
package openapi

// rules310 is the rule set of OpenAPI 3.1.0: kin-openapi's document
// validation with OpenAPI 3.1 / JSON Schema 2020-12 semantics (OAV-001),
// then the x-yongol* extensions (OAV-002), the path parameters kin-openapi
// lets pass (a name twice in one path, OAV-003; two names in one router
// place, OAV-004), required names no property declares (OAV-005), the
// error responses the generated failure() answers with a JSON body (no
// application/json schema, OAV-006; no required string code and error,
// OAV-007) and the lint of request body fields (password minLength
// OAL-001, email format OAL-002) and the value of x-yongol-token-type
// (OAV-009) and of x-yongol-observe (OAV-002).
func rules310() []rule {
	return []rule{
		{name: "spec", check: spec310},
		{name: "extensions", check: extensionDiagnostics},
		{name: "path-param-repeat", check: repeatedPathParams},
		{name: "path-param-conflict", check: wildcardConflicts},
		{name: "required-undeclared", check: undeclaredRequired},
		{name: "error-body-missing", check: errorBodyMissing},
		{name: "error-body-fields", check: errorBodyFields},
		{name: "password-min-length", check: passwordMinLength},
		{name: "email-format", check: emailFormat},
		{name: "token-type", check: tokenTypeValues},
		{name: "observe", check: observeRoutes},
	}
}
