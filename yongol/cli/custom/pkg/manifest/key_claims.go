package manifest

// KeyClaims are the current-claim keys a request with an API key has beside
// the declared claims: the id of the key's row and its scopes.
var KeyClaims = []string{"api-key-id", "scopes"}
