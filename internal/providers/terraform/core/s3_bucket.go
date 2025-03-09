package core

import (
	"fmt"
	"strings"

	"harbinger/internal/models"
)

// S3BucketModule provides S3 bucket functionality
type S3BucketModule struct {
	// Base implementation
}

// NewS3BucketModule creates a new S3 bucket module
func NewS3BucketModule() *S3BucketModule {
	return &S3BucketModule{}
}

// Name returns the module name
func (m *S3BucketModule) Name() string {
	return "aws.s3.Bucket"
}

// Description returns the module description
func (m *S3BucketModule) Description() string {
	return "Creates an AWS S3 bucket with recommended security settings"
}

// DefaultParameters returns the default parameter values
func (m *S3BucketModule) DefaultParameters() map[string]interface{} {
	return map[string]interface{}{
		"acl":                "private",
		"versioning_enabled": false,
		"encryption_enabled": true,
		"public_access":      false,
	}
}

// RequiredParameters returns the required parameters
func (m *S3BucketModule) RequiredParameters() []string {
	return []string{"name"}
}

// Examples returns example annotations
func (m *S3BucketModule) Examples() []string {
	return []string{
		"// @infra:resource s3 app-assets",
		"// @infra:param name=\"my-app-assets\"",
		"// @infra:param acl=\"private\"",
		"// @infra:param versioning_enabled=true",
	}
}

// ValidateParameters validates the provided parameters
func (m *S3BucketModule) ValidateParameters(params map[string]interface{}) []string {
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
		if !strings.HasPrefix(name, "app-") && !strings.HasPrefix(name, "data-") && !strings.HasPrefix(name, "log-") {
			errors = append(errors, "bucket name should start with app-, data-, or log- prefix for organizational purposes")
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

// GenerateTerraform generates Terraform code for this module
func (m *S3BucketModule) GenerateTerraform(component models.ResourceComponent, indent int) (string, error) {
	var sb strings.Builder

	// Extract parameters with defaults
	params := m.DefaultParameters()
	for k, v := range component.Parameters {
		params[k] = v
	}

	// Convert to Terraform module
	indentStr := strings.Repeat(" ", indent)
	sb.WriteString(fmt.Sprintf("%smodule \"%s\" {\n", indentStr, normalizeResourceName(component.Name)))
	sb.WriteString(fmt.Sprintf("%s  source  = \"terraform-aws-modules/s3-bucket/aws\"\n", indentStr))
	sb.WriteString(fmt.Sprintf("%s  version = \"3.7.0\"\n\n", indentStr))

	// Map our simplified parameters to Terraform module parameters
	bucketName, _ := params["name"].(string)
	sb.WriteString(fmt.Sprintf("%s  bucket = \"%s\"\n", indentStr, bucketName))

	// Add ACL parameter
	acl, _ := params["acl"].(string)
	sb.WriteString(fmt.Sprintf("%s  acl    = \"%s\"\n", indentStr, acl))

	// Add versioning configuration
	versioningEnabled, _ := params["versioning_enabled"].(bool)
	sb.WriteString(fmt.Sprintf("%s  versioning = {\n", indentStr))
	sb.WriteString(fmt.Sprintf("%s    enabled = %t\n", indentStr, versioningEnabled))
	sb.WriteString(fmt.Sprintf("%s  }\n", indentStr))

	// Add server-side encryption configuration
	encryptionEnabled, _ := params["encryption_enabled"].(bool)
	if encryptionEnabled {
		sb.WriteString(fmt.Sprintf("%s  server_side_encryption_configuration = {\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s    rule = {\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s      apply_server_side_encryption_by_default = {\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s        sse_algorithm = \"AES256\"\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s      }\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s    }\n", indentStr))
		sb.WriteString(fmt.Sprintf("%s  }\n", indentStr))
	}

	// Add public access block configuration
	publicAccess, _ := params["public_access"].(bool)
	sb.WriteString(fmt.Sprintf("%s  block_public_acls       = %t\n", indentStr, !publicAccess))
	sb.WriteString(fmt.Sprintf("%s  block_public_policy     = %t\n", indentStr, !publicAccess))
	sb.WriteString(fmt.Sprintf("%s  ignore_public_acls      = %t\n", indentStr, !publicAccess))
	sb.WriteString(fmt.Sprintf("%s  restrict_public_buckets = %t\n", indentStr, !publicAccess))

	// Add tags
	sb.WriteString(fmt.Sprintf("%s  tags = local.common_tags\n", indentStr))

	sb.WriteString(fmt.Sprintf("%s}\n", indentStr))

	return sb.String(), nil
}

// normalizeResourceName converts a component name to a valid Terraform identifier
func normalizeResourceName(name string) string {
	// Replace non-alphanumeric characters with underscores
	result := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, name)
	return result
}
