package sqs

import (
	"fmt"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/sqsqueue"

	"harbinger/internal/models"
	"harbinger/internal/providers/cdktf/common"
)

// QueueModule provides standard SQS queue functionality
type QueueModule struct {
	// Base implementation
}

// New creates a new standard SQS queue module
func New() *QueueModule {
	return &QueueModule{}
}

// Name returns the module name
func (m *QueueModule) Name() string {
	return "aws.sqs.Queue"
}

// Description returns the module description
func (m *QueueModule) Description() string {
	return "Creates an AWS SQS standard queue with recommended golden-path settings"
}

// DefaultParameters returns the default parameter values with golden-path recommendations
func (m *QueueModule) DefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"fifo_queue":                        false,
		"visibility_timeout_seconds":        30,              // 30 seconds - good balance for most workloads
		"message_retention_seconds":         1209600,         // 14 days - maximum retention for compliance
		"max_message_size":                  262144,          // 256 KB - maximum allowed
		"delay_seconds":                     0,               // No delay by default
		"receive_wait_time_seconds":         20,              // Enable long polling for cost optimization
		"max_receive_count":                 3,               // Dead letter queue after 3 failed attempts
		"kms_master_key_id":                 "alias/aws/sqs", // Use AWS managed key for encryption
		"kms_data_key_reuse_period_seconds": 300,             // 5 minutes - good balance between security and performance
		"enable_dead_letter_queue":          true,            // Enable DLQ for better error handling
		"dead_letter_queue_suffix":          "-dlq",          // Standard suffix for DLQ naming
	}
}

// RequiredParameters returns the required parameters
func (m *QueueModule) RequiredParameters() []string {
	return []string{"name"}
}

// Examples returns example annotations
func (m *QueueModule) Examples() []string {
	return []string{
		"// @infra:resource sqs.queue order-processing-queue",
		"// @infra:param name=\"order-processing\"",
		"// @infra:param visibility_timeout_seconds=60",
		"// @infra:param message_retention_seconds=1209600",
		"// @infra:param receive_wait_time_seconds=20",
		"// @infra:param max_receive_count=5",
		"// @infra:param kms_master_key_id=\"alias/aws/sqs\"",
		"// @infra:param enable_dead_letter_queue=true",
	}
}

// ValidateParameters validates the provided parameters
func (m *QueueModule) ValidateParameters(params map[string]interface{}) []string {
	var errors []string

	// Check required parameters
	for _, required := range m.RequiredParameters() {
		if _, ok := params[required]; !ok {
			errors = append(errors, fmt.Sprintf("parameter '%s' is required for SQS queues", required))
		}
	}

	// Validate queue name doesn't end with .fifo (this is for standard queues)
	if name, ok := params["name"].(string); ok {
		if len(name) >= 5 && name[len(name)-5:] == ".fifo" {
			errors = append(errors, "standard queue name must not end with '.fifo'")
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

	// Validate max receive count (1-1000)
	if maxReceiveCount, ok := params["max_receive_count"].(float64); ok {
		if maxReceiveCount < 1 || maxReceiveCount > 1000 {
			errors = append(errors, "max_receive_count must be between 1 and 1000")
		}
	}

	return errors
}

// GenerateCDKTF creates a standard SQS queue with CDKTF
func (m *QueueModule) GenerateCDKTF(scope constructs.Construct, id string, component models.ResourceComponent) constructs.Construct {
	// Extract parameters with defaults
	params := m.DefaultParameters()
	for k, v := range component.Parameters {
		params[k] = v
	}

	// Extract basic properties
	queueName, _ := params["name"].(string)

	// Create main queue config
	queueConfig := &sqsqueue.SqsQueueConfig{
		Name:      common.StringValue(queueName),
		FifoQueue: common.BoolValue(false),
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
	tags["QueueType"] = common.StringValue("standard")

	// Add any custom tags
	if tagsMap, ok := params["tags"].(map[string]interface{}); ok {
		for k, v := range tagsMap {
			if strVal, ok := v.(string); ok {
				tags[k] = common.StringValue(strVal)
			}
		}
	}

	queueConfig.Tags = &tags

	// Create dead letter queue if enabled and configure redrive policy
	if enableDLQ, ok := params["enable_dead_letter_queue"].(bool); ok && enableDLQ {
		dlqSuffix, _ := params["dead_letter_queue_suffix"].(string)
		dlqName := queueName + dlqSuffix
		dlqId := id + "_dlq"

		// Create DLQ config with similar settings but no redrive policy
		dlqConfig := &sqsqueue.SqsQueueConfig{
			Name:                         common.StringValue(dlqName),
			FifoQueue:                    common.BoolValue(false),
			VisibilityTimeoutSeconds:     queueConfig.VisibilityTimeoutSeconds,
			MessageRetentionSeconds:      queueConfig.MessageRetentionSeconds,
			MaxMessageSize:               queueConfig.MaxMessageSize,
			DelaySeconds:                 queueConfig.DelaySeconds,
			ReceiveWaitTimeSeconds:       queueConfig.ReceiveWaitTimeSeconds,
			KmsMasterKeyId:               queueConfig.KmsMasterKeyId,
			KmsDataKeyReusePeriodSeconds: queueConfig.KmsDataKeyReusePeriodSeconds,
		}

		// DLQ tags
		dlqTags := make(map[string]*string)
		dlqTags["ManagedBy"] = common.StringValue("harbinger")
		dlqTags["QueueType"] = common.StringValue("dead-letter")
		dlqTags["ParentQueue"] = common.StringValue(queueName)

		// Add custom tags to DLQ as well
		if tagsMap, ok := params["tags"].(map[string]interface{}); ok {
			for k, v := range tagsMap {
				if strVal, ok := v.(string); ok {
					dlqTags[k] = common.StringValue(strVal)
				}
			}
		}

		dlqConfig.Tags = &dlqTags

		// Create the DLQ
		dlq := sqsqueue.NewSqsQueue(scope, common.StringValue(dlqId), dlqConfig)

		// Configure redrive policy on main queue
		if maxReceiveCount, ok := params["max_receive_count"].(float64); ok {
			redrivePolicy := fmt.Sprintf(`{"deadLetterTargetArn":"%s","maxReceiveCount":%d}`,
				*dlq.Arn(), int(maxReceiveCount))
			queueConfig.RedrivePolicy = common.StringValue(redrivePolicy)
		}
	}

	// Create the main queue (only once, with DLQ redrive policy if configured)
	queue := sqsqueue.NewSqsQueue(scope, common.StringValue(id), queueConfig)

	return queue
}
