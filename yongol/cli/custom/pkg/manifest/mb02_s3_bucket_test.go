//ff:func feature=manifest type=test control=sequence
//ff:what mb02S3Bucket — s3인데 bucket이 없거나 비면 file.s3.bucket에서 걸린다
package manifest

import "testing"

func TestMb02S3Bucket(t *testing.T) {
	expectFindings(t, mb02S3Bucket(testInput(t, "file:\n  backend: s3\n  s3:\n    bucket: b\n")))
	expectFindings(t, mb02S3Bucket(testInput(t, "file:\n  backend: local\n")))
	expectFindings(t, mb02S3Bucket(testInput(t, "kind: Project\n")))
	expectFindings(t, mb02S3Bucket(testInput(t, "file:\n  backend: s3\n")), "file.s3.bucket")
	expectFindings(t, mb02S3Bucket(testInput(t, "file:\n  backend: s3\n  s3:\n    region: r\n")), "file.s3.bucket")
}
