//ff:func feature=manifest type=helper control=sequence
//ff:what mcHasSettings — cors 블록에 enabled 말고 다른 설정이 하나라도 있는지 본다
package manifest

// mcHasSettings reports whether c sets anything besides enabled.
func mcHasSettings(c *CORS) bool {
	return len(c.AllowOrigins) > 0 || len(c.AllowMethods) > 0 || len(c.AllowHeaders) > 0 ||
		len(c.ExposeHeaders) > 0 || c.AllowCredentials || c.MaxAge != ""
}
