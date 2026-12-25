//ff:func feature=generate type=util control=sequence
//ff:what iosProject.Object — project.pbxproj 객체의 식별자: 종류와 이름에서 정해지는 16진수 24자리
package generate

import (
	"crypto/sha256"
	"fmt"
)

// Object returns the identifier of an object of project.pbxproj. It depends
// on kind and name alone, so every generation writes the same project.
func (iosProject) Object(kind, name string) string {
	sum := sha256.Sum256([]byte(kind + "\x00" + name))
	return fmt.Sprintf("%X", sum[:12])
}
