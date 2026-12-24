//ff:func feature=manifest type=rule control=sequence
//ff:what mb02S3Bucket — file.backend가 s3인데 s3.bucket이 비었다
package manifest

import policy "github.com/park-jun-woo/yongol/pkg/manifest/internal/manifest"

// mb02S3Bucket finds file.backend: s3 without a file.s3.bucket.
func mb02S3Bucket(in *input) []Finding {
	f := in.m.File
	if f == nil {
		return nil
	}
	var bucket string
	if f.S3 != nil {
		bucket = f.S3.Bucket
	}
	if !manifestCase(policy.CheckingMFL014, map[string]any{"bucket": bucket, "backend": f.Backend}) {
		return nil
	}
	return []Finding{{Path: "file.s3.bucket", Message: "file.backend is \"s3\" but file.s3.bucket is empty"}}
}
