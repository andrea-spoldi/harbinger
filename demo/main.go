package main

import "fmt"

// @infra:resource sqs.fifo order-queue
// @infra:param name="order-processing.fifo"
// @infra:param content_based_deduplication=true
// @infra:param visibility_timeout_seconds=60
// @infra:param message_retention_seconds=1209600
// @infra:param fifo_throughput_limit="perMessageGroupId"
func processOrders() {
	fmt.Println("Processing orders from SQS FIFO queue")
}

// @infra:resource aws.s3.Bucket comparison-bucket
// @infra:param name="test-comparison-bucket"
// @infra:param acl="private"
// @infra:param versioning_enabled=true
func uploadFiles() {
	fmt.Println("Uploading files to S3 bucket")
}

func main() {
	processOrders()
	uploadFiles()
}
