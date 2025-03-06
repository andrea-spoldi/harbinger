package main

import "fmt"

// @infra:resource aws.s3.Bucket user-content-bucket
// @infra:param name="user-content-storage"
// @infra:param acl="private"
// @infra:param versioning_enabled=true
func uploadUserContent() {
	fmt.Println("Uploading user content to S3...")
}

// @infra:resource aws.dynamodb.Table users-table
// @infra:param name="users"
// @infra:param billing_mode="PAY_PER_REQUEST"
// @infra:param hash_key="user_id"
// @infra:depends_on aws.s3.Bucket:user-content-bucket
func getUserData() {
	fmt.Println("Getting user data from DynamoDB...")
}

// @infra:resource aws.lambda.Function process-user-data
// @infra:param name="process-user-data"
// @infra:param runtime="nodejs14.x"
// @infra:param memory_size=256
// @infra:depends_on aws.dynamodb.Table:users-table
func processUserData() {
	fmt.Println("Processing user data with Lambda...")
}

func main() {
	fmt.Println("Example infrastructure application")
	uploadUserContent()
	getUserData()
	processUserData()
}
