//ff:func feature=manifest type=util control=sequence
//ff:what Claim.UnmarshalText — "key:type" 또는 "key"를 읽는다. 빈 키·두 번째 콜론은 오류
package manifest

import (
	"errors"
	"strings"
)

// UnmarshalText reads a claim written "key:type" or "key". The type is
// left empty when omitted (MFV-013 reports it). An empty key or a second
// colon is a parse error (MFP-008): it was silently cut by the legacy parser.
func (c *Claim) UnmarshalText(b []byte) error {
	key, typ, _ := strings.Cut(string(b), ":")
	if key == "" {
		return errors.New("claim must be written \"key:type\" (empty key)")
	}
	if strings.Contains(typ, ":") {
		return errors.New("claim must be written \"key:type\" (more than one ':')")
	}
	c.Key, c.Type = key, typ
	return nil
}
