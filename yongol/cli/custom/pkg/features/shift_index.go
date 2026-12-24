//ff:func feature=features type=parser control=sequence
//ff:what shiftIndex — "목록[i]…" 키 경로의 번호를 off만큼 민다(합친 Document의 번호로)
package features

import (
	"fmt"
	"strconv"
	"strings"
)

// shiftIndex renumbers path, which starts with list+"[", by off:
// "features[1].ops[0]" with off 2 becomes "features[3].ops[0]".
func shiftIndex(path, list string, off int) string {
	end := strings.Index(path, "]")
	i, _ := strconv.Atoi(path[len(list)+1 : end])
	return fmt.Sprintf("%s[%d]%s", list, i+off, path[end+1:])
}
