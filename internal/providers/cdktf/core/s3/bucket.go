package s3

import (
	"fmt"
	"strings"

	"harbinger/internal/models"
	"harbinger/internal/providers/cdktf/common"

	"github.com/aws/constructs-go/constructs/v10"
	"github.com/cdktf/cdktf-provider-aws-go/aws/v19/s3bucket"
)

// BucketModule provides S3 bucket functionality
type BucketModule struct {
	// Base implementation
}

// New creates a new S3 bucket module
func New() *BucketModule {
	return &BucketModule{}
}

// Name returns the module name
func (m *BucketModule) Name() string {
	return "aws.s3.Bucket"
}

// Description returns the module description
func (m *BucketModule) Description() string {
	return "Creates an AWS S3 bucket with recommended security settings"
}

// DefaultParameters returns the default parameter values
func (m *BucketModule) DefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"acl":                "private",
		"versioning_enabled": false,
		"encryption_enabled": true,
		"public_access":      false,
	}
}

// RequiredParameters returns the required parameters
func (m *BucketModule) RequiredParameters() []string {
	return []string{"name"}
}

// Examples returns example annotations
func (m *BucketModule) Examples() []string {
	return []string{
		"// @infra:resource s3 app-assets",
		"// @infra:param name=\"my-app-assets\"",
		"// @infra:param acl=\"private\"",
		"// @infra:param versioning_enabled=true",
	}
}

// ValidateParameters validates the provided parameters
func (m *BucketModule) ValidateParameters(params map[string]interface{}) []string {
	var errors []string

	// Check required parameters
	if _, ok := params["name"]; !ok {
		errors = append(errors, "parameter 'name' is required for S3 buckets")
	}

	// Validate bucket name
	if name, ok := params["name"].(string); ok {
		if len(name) < 3 || len(name) > 63 {
			errors = append(errors, "bucket name must be between 3 and 63 characters")
		}
	}

	// Validate ACL
	if acl, ok := params["acl"].(string); ok {
		validACLs := []string{"private", "public-read", "public-read-write", "authenticated-read"}
		valid := false
		for _, validACL := range validACLs {
			if acl == validACL {
				valid = true
				break
			}
		}
		if !valid {
			errors = append(errors, fmt.Sprintf("invalid ACL '%s'. Valid values are: %s", acl, strings.Join(validACLs, ", ")))
		}
	}

	return errors
}

// GenerateCDKTF creates an S3 bucket with CDKTF
func (m *BucketModule) GenerateCDKTF(scope constructs.Construct, id string, component models.ResourceComponent) constructs.Construct {
	// Extract parameters with defaults
	params := m.DefaultParameters()
	for k, v := range component.Parameters {
		params[k] = v
	}

	// Extract basic properties
	bucketName, _ := params["name"].(string)
	// acl, _ := params["acl"].(string)
	versioningEnabled, _ := params["versioning_enabled"].(bool)
	encryptionEnabled, _ := params["encryption_enabled"].(bool)

	// Create bucket config
	bucketConfig := &s3bucket.S3BucketConfig{
		Bucket: common.StringValue(bucketName),
		Versioning: &s3bucket.S3BucketVersioning{
			Enabled: common.BoolValue(versioningEnabled),
		},
	}

	// Add encryption if enabled
	if encryptionEnabled {
		bucketConfig.ServerSideEncryptionConfiguration = &s3bucket.S3BucketServerSideEncryptionConfiguration{
			Rule: &s3bucket.S3BucketServerSideEncryptionConfigurationRule{
				ApplyServerSideEncryptionByDefault: &s3bucket.S3BucketServerSideEncryptionConfigurationRuleApplyServerSideEncryptionByDefault{
					SseAlgorithm: common.StringValue("AES256"),
				},
			},
		}
	}

	// Handle public access settings TODO
	//publicAccess, _ := params["public_access"].(bool)
	// bucketConfig.BlockPublicAcls = common.BoolValue(!publicAccess)
	// bucketConfig.BlockPublicPolicy = common.BoolValue(!publicAccess)
	// bucketConfig.IgnorePublicAcls = common.BoolValue(!publicAccess)
	// bucketConfig.RestrictPublicBuckets = common.BoolValue(!publicAccess)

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

	bucketConfig.Tags = &tags

	// Create the bucket
	bucket := s3bucket.NewS3Bucket(scope, common.StringValue(id), bucketConfig)

	// TODO
	// // Set OwnershipRule

	// bucketOwnershipRuleConfig := &s3bucketownershipcontrols.S3BucketOwnershipControlsConfig{
	// 	Bucket: common.StringValue(bucketName),
	// 	DependsOn: []cdktf.ITerraformDependable{bucket},
	// 	Rule: *s3bucketownershipcontrols.S3BucketOwnershipControlsRule,
	// }

	// // Set ACL
	// bucketAclConfig := &s3bucketacl.S3BucketAclConfig{
	// 	Acl:    common.StringValue(acl),
	// 	Bucket: common.StringValue(bucketName),
	// }

	// // Create the bucket ownership rule
	// s3bucketownershipcontrols.NewS3BucketOwnershipControls(scope, common.StringValue(id+"-ownership"), bucketOwnershipRuleConfig)

	// // Create the bucket ACL
	// s3bucketacl.NewS3BucketAcl(scope, common.StringValue(id+"-acl"), bucketAclConfig)

	return bucket
}
