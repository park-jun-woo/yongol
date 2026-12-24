//ff:func feature=openapi type=util control=sequence
//ff:what readSource — 열을 바이트로 바꿀 원문(못 읽으면 nil: 열은 그대로)
package openapi

import "os"

// readSource returns the bytes of the file at path, or nil when it cannot
// be read (diagnostic.ByteCol then keeps the column as it is).
func readSource(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}
