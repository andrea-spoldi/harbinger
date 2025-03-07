package main

import "fmt"

// @infra:resource aws.s3.Bucket user-content-bucket
// @infra:param name="user-content-storage"
// @infra:param acl="private"
// @infra:param versioning_enabled=true
func uploadUserContent() {
	fmt.Println("Uploading user content to S3...")
}
