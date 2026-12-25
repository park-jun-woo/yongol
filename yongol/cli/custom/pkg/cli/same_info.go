//ff:func feature=cli type=util control=sequence
//ff:what sameInfo — 두 파일 정보가 같은 파일의 바뀌지 않은 상태인지(동일 파일·종류와 권한·크기·수정 시각)
package cli

import (
	"io/fs"
	"os"
)

func sameInfo(a, b fs.FileInfo) bool {
	return os.SameFile(a, b) && a.Mode() == b.Mode() && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}
