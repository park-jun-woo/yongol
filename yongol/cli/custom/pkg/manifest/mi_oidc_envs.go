//ff:func feature=manifest type=helper control=sequence
//ff:what miOIDCEnvs — oidc 블록의 환경 변수 이름 키와 적은 값(문서 순서)
package manifest

// miOIDCEnvs lists the keys of o that name environment variables with
// their values, in document order.
func miOIDCEnvs(o *OIDC) [][2]string {
	return [][2]string{
		{"client_id_env", o.ClientIDEnv},
		{"client_secret_env", o.ClientSecretEnv},
		{"redirect_url_env", o.RedirectURLEnv},
		{"allowed_emails_env", o.AllowedEmailsEnv},
	}
}
