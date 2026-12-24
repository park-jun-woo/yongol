//ff:func feature=features type=util control=sequence
//ff:what digest — 정규화한 값을 JSON으로 적어 SHA-256 해시 문자열("sha256:<hex>")로
package features

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// hashScheme is written before every hashed value, so a change in the
// normalization (a new field, another encoding) can bump it and no old
// hash collides with a new one. v2: states became an initial state plus
// state → next states (v1 hashed a sorted list of state values).
const hashScheme = "yongol-features/v2\n"

// digest hashes v, one of the canon* types. encoding/json writes struct
// fields in declaration order and map keys sorted, so equal models give
// equal bytes; those types cannot fail to encode.
func digest(v any) string {
	b, _ := json.Marshal(v)
	sum := sha256.Sum256(append([]byte(hashScheme), b...))
	return "sha256:" + hex.EncodeToString(sum[:])
}
