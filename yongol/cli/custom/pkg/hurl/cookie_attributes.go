package hurl

// cookieAttributes maps the lower-case cookie attribute names of a cookie
// query ("name[attr]") to their canonical spelling.
var cookieAttributes = map[string]string{
	"value": "Value", "expires": "Expires", "max-age": "Max-Age", "domain": "Domain",
	"path": "Path", "secure": "Secure", "httponly": "HttpOnly", "samesite": "SameSite",
}
