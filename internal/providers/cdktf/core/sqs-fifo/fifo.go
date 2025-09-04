package sqsfifo

import (
	"fmt"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/sqsqueue"

	"harbinger/internal/models"
	"harbinger/internal/providers/cdktf/common"
)

// FifoModule provides SQS FIFO queue functionality
type FifoModule struct {
	// Base implementation
}

// New creates a new SQS FIFO queue module
func New() *FifoModule {
	return &FifoModule{}
}

// Name returns the module name
func (m *FifoModule) Name() string {
	return "aws.sqs.Fifo"
}

// Description returns the module description
func (m *FifoModule) Description() string {
	return "Creates an AWS SQS FIFO queue with recommended settings"
}

// DefaultParameters returns the default parameter values
func (m *FifoModule) DefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"fifo_queue":                        true,
		"content_based_deduplication":       true,
		"deduplication_scope":               "queue",
		"fifo_throughput_limit":             "perQueue",
		"visibility_timeout_seconds":        30,
		"message_retention_seconds":         1209600, // 14 days
		"max_message_size":                  262144,  // 256 KB
		"delay_seconds":                     0,
		"receive_wait_time_seconds":         0,
		"kms_master_key_id":                 "",
		"kms_data_key_reuse_period_seconds": 300,
	}
}

// RequiredParameters returns the required parameters
func (m *FifoModule) RequiredParameters() []string {
	return []string{"name"}
}

// Examples returns example annotations
func (m *FifoModule) Examples() []string {
	return []string{
		"// @infra:resource sqs.fifo order-processing-queue",
		"// @infra:param name=\"order-processing.fifo\"",
		"// @infra:param content_based_deduplication=true",
		"// @infra:param visibility_timeout_seconds=60",
		"// @infra:param message_retention_seconds=1209600",
		"// @infra:param fifo_throughput_limit=\"perMessageGroupId\"",
		"// @infra:param kms_master_key_id=\"alias/aws/sqs\"",
	}
}

// ValidateParameters validates the provided parameters
func (m *FifoModule) ValidateParameters(params map[string]interface{}) []string {
	var errors []string

	// Check required parameters
	for _, required := range m.RequiredParameters() {
		if _, ok := params[required]; !ok {
			errors = append(errors, fmt.Sprintf("parameter '%s' is required for SQS FIFO queues", required))
		}
	}

	// Validate queue name ends with .fifo
	if name, ok := params["name"].(string); ok {
		if len(name) < 5 || name[len(name)-5:] != ".fifo" {
			errors = append(errors, "FIFO queue name must end with '.fifo'")
		}
	}

	// Validate fifo_throughput_limit
	if throughputLimit, ok := params["fifo_throughput_limit"].(string); ok {
		if throughputLimit != "perQueue" && throughputLimit != "perMessageGroupId" {
			errors = append(errors, "fifo_throughput_limit must be either 'perQueue' or 'perMessageGroupId'")
		}
	}

	// Validate deduplication_scope
	if dedupScope, ok := params["deduplication_scope"].(string); ok {
		if dedupScope != "queue" && dedupScope != "messageGroup" {
			errors = append(errors, "deduplication_scope must be either 'queue' or 'messageGroup'")
		}
	}

	// Validate visibility timeout (0-43200 seconds)
	if visibilityTimeout, ok := params["visibility_timeout_seconds"].(float64); ok {
		if visibilityTimeout < 0 || visibilityTimeout > 43200 {
			errors = append(errors, "visibility_timeout_seconds must be between 0 and 43200")
		}
	}

	// Validate message retention (60-1209600 seconds)
	if messageRetention, ok := params["message_retention_seconds"].(float64); ok {
		if messageRetention < 60 || messageRetention > 1209600 {
			errors = append(errors, "message_retention_seconds must be between 60 and 1209600")
		}
	}

	// Validate max message size (1024-262144 bytes)
	if maxMessageSize, ok := params["max_message_size"].(float64); ok {
		if maxMessageSize < 1024 || maxMessageSize > 262144 {
			errors = append(errors, "max_message_size must be between 1024 and 262144")
		}
	}

	// Validate delay seconds (0-900 seconds)
	if delaySeconds, ok := params["delay_seconds"].(float64); ok {
		if delaySeconds < 0 || delaySeconds > 900 {
			errors = append(errors, "delay_seconds must be between 0 and 900")
		}
	}

	// Validate receive wait time (0-20 seconds)
	if receiveWaitTime, ok := params["receive_wait_time_seconds"].(float64); ok {
		if receiveWaitTime < 0 || receiveWaitTime > 20 {
			errors = append(errors, "receive_wait_time_seconds must be between 0 and 20")
		}
	}

	return errors
}

// GenerateCDKTF creates a SQS FIFO queue with CDKTF
func (m *FifoModule) GenerateCDKTF(scope constructs.Construct, id string, component models.ResourceComponent) constructs.Construct {
	// Extract parameters with defaults
	params := m.DefaultParameters()
	for k, v := range component.Parameters {
		params[k] = v
	}

	// Extract basic properties
	queueName, _ := params["name"].(string)

	// Create queue config
	queueConfig := &sqsqueue.SqsQueueConfig{
		Name:      common.StringValue(queueName),
		FifoQueue: common.BoolValue(true),
	}

	// Set FIFO-specific parameters
	if contentBasedDedup, ok := params["content_based_deduplication"].(bool); ok {
		queueConfig.ContentBasedDeduplication = common.BoolValue(contentBasedDedup)
	}

	if dedupScope, ok := params["deduplication_scope"].(string); ok {
		queueConfig.DeduplicationScope = common.StringValue(dedupScope)
	}

	if throughputLimit, ok := params["fifo_throughput_limit"].(string); ok {
		queueConfig.FifoThroughputLimit = common.StringValue(throughputLimit)
	}

	// Set standard queue parameters
	if visibilityTimeout, ok := params["visibility_timeout_seconds"].(float64); ok {
		queueConfig.VisibilityTimeoutSeconds = common.NumberValue(visibilityTimeout)
	}

	if messageRetention, ok := params["message_retention_seconds"].(float64); ok {
		queueConfig.MessageRetentionSeconds = common.NumberValue(messageRetention)
	}

	if maxMessageSize, ok := params["max_message_size"].(float64); ok {
		queueConfig.MaxMessageSize = common.NumberValue(maxMessageSize)
	}

	if delaySeconds, ok := params["delay_seconds"].(float64); ok {
		queueConfig.DelaySeconds = common.NumberValue(delaySeconds)
	}

	if receiveWaitTime, ok := params["receive_wait_time_seconds"].(float64); ok {
		queueConfig.ReceiveWaitTimeSeconds = common.NumberValue(receiveWaitTime)
	}

	// Set KMS encryption if specified
	if kmsKeyId, ok := params["kms_master_key_id"].(string); ok && kmsKeyId != "" {
		queueConfig.KmsMasterKeyId = common.StringValue(kmsKeyId)

		if kmsDataKeyReuse, ok := params["kms_data_key_reuse_period_seconds"].(float64); ok {
			queueConfig.KmsDataKeyReusePeriodSeconds = common.NumberValue(kmsDataKeyReuse)
		}
	}

	// Extract tags
	tags := make(map[string]*string)
	tags["ManagedBy"] = common.StringValue("harbinger")

	// Add any custom tags
	if tagsMap, ok := params["tags"].(map[string]interface{}); ok {
		for k, v := range tagsMap {
			if strVal, ok := v.(string); ok {
				tags[k] = common.StringValue(strVal)
			}
		}
	}

	queueConfig.Tags = &tags

	// Create the queue
	queue := sqsqueue.NewSqsQueue(scope, common.StringValue(id), queueConfig)

	return queue
}
